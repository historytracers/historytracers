// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/gob"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	git "github.com/go-git/go-git/v5"

	"github.com/google/uuid"
	"github.com/historytracers/common"
	_ "modernc.org/sqlite"
)

var srv *http.Server
var pageURL string
var contentDir string
var rootDir string
var accessLog *log.Logger
var viewerToken string
var tlsCertFile string
var tlsKeyFile string
var useTLS bool

var appVersion = "1.0.0"

func versionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]string{
		"version":      appVersion,
		"releases_url": "https://github.com/historytracers/historytracers/releases",
	})
}

var tokenMu sync.RWMutex

// currentToken returns the current viewer token. Handlers run concurrently,
// so every access to viewerToken goes through tokenMu.
func currentToken() string {
	tokenMu.RLock()
	defer tokenMu.RUnlock()
	return viewerToken
}

func checkToken(r *http.Request) bool {
	tk := currentToken()
	return tk != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-HT-Token")), []byte(tk)) == 1
}

func rotateToken() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		log.Fatalf("Cannot generate secure token: %v", err)
	}
	tk := hex.EncodeToString(buf)
	tokenMu.Lock()
	viewerToken = tk
	tokenMu.Unlock()
	return tk
}

// isLoopbackHost reports whether the host part of a Host header or URL
// authority names the local machine.
func isLoopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// originGuard blocks requests that do not come from the editor's own pages.
// The server only listens on 127.0.0.1, but any web page open in the user's
// browser can still send simple (form-encoded) POSTs or GETs to it (CSRF), or
// reach it through a DNS-rebound host name. The Host header must therefore
// name the loopback interface, and a request carrying an Origin, or a
// Sec-Fetch-Site of "cross-site", must come from this same origin.
func originGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(u.Host, r.Host) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func openExternalHandler(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("url")
	if target == "" {
		http.Error(w, "missing url", http.StatusBadRequest)
		return
	}
	parsed, err := url.Parse(target)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		http.Error(w, "invalid url scheme", http.StatusBadRequest)
		return
	}
	if parsed.User != nil {
		http.Error(w, "invalid url", http.StatusBadRequest)
		return
	}
	if strings.ContainsAny(target, "\n\r\x00") {
		http.Error(w, "invalid url", http.StatusBadRequest)
		return
	}
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", target}
	case "darwin":
		cmd = "open"
		args = []string{target}
	default:
		cmd = "xdg-open"
		args = []string{target}
	}
	if err := exec.Command(cmd, args...).Start(); err != nil {
		log.Printf("Warning: cannot open external URL: %v", err)
		http.Error(w, "cannot open url", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// jsString encodes s as a JSON double-quoted string literal safe for
// embedding inside a <script> block. encoding/json HTML-escapes <, > and &
// (as \u003c, \u003e, \u0026), which prevents </script> breakout that %q
// does not stop.
func jsString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}

// sanitizeLabelPath rejects values containing characters that break out of
// JS string literals or HTML attributes. Legitimate file paths and option
// values never contain them.
func sanitizeLabelPath(s string) string {
	if strings.ContainsAny(s, "<>\"'`\n\r\x00") {
		return ""
	}
	if len(s) > 1024 {
		return ""
	}
	return s
}

// clampLen truncates s to at most max bytes (on a UTF-8 boundary).
func clampLen(s string, max int) string {
	if len(s) <= max {
		return s
	}
	s = s[:max]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

// sanitizeMetricsLabel escapes s for use as a Prometheus label value:
// backslash, double quote and newlines are escaped, control characters are
// stripped, and the result is capped. Unlike Go %q this keeps UTF-8 text
// intact so non-ASCII names stay readable in /metrics.
func sanitizeMetricsLabel(s string) string {
	s = clampLen(s, 128)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if unicode.IsControl(r) {
				continue
			}
			b.WriteRune(r)
		}
	}
	return b.String()
}

var validEditorLangs = map[string]bool{
	"en-US": true,
	"pt-BR": true,
	"es-ES": true,
}

var validEditorDesigns = map[string]bool{
	"default": true,
	"light":   true,
}

// isValidIndexName reports whether s is a safe language index basename
// (e.g. "index", "atlas"): no separators, no parent references, bounded.
func isValidIndexName(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	if s == "." || s == ".." || strings.HasPrefix(s, ".") {
		return false
	}
	if strings.Contains(s, "..") {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// escapeHTMLText escapes s for embedding as HTML text content.
func escapeHTMLText(s string) string {
	r := strings.ReplaceAll(s, "&", "&amp;")
	r = strings.ReplaceAll(r, "<", "&lt;")
	r = strings.ReplaceAll(r, ">", "&gt;")
	r = strings.ReplaceAll(r, `"`, "&quot;")
	r = strings.ReplaceAll(r, "'", "&#39;")
	return r
}

type devEntry struct {
	Type     string `json:"type"`
	Message  string `json:"message"`
	URL      string `json:"url"`
	Method   string `json:"method"`
	Status   int    `json:"status"`
	Duration int64  `json:"duration"`
	Time     int64  `json:"time"`
}

var (
	devLog []devEntry
	devMu  sync.Mutex
	devMax = 500
)

func devLogHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		if !checkToken(r) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		entry := devEntry{
			Type:     clampLen(r.FormValue("type"), 32),
			Message:  clampLen(r.FormValue("message"), 8192),
			URL:      clampLen(r.FormValue("url"), 2048),
			Method:   clampLen(r.FormValue("method"), 16),
			Duration: parseInt64(r.FormValue("duration")),
			Time:     parseInt64(r.FormValue("time")),
		}
		if s := r.FormValue("status"); s != "" {
			fmt.Sscanf(s, "%d", &entry.Status)
		}
		if entry.Time == 0 {
			entry.Time = time.Now().UnixMilli()
		}
		devMu.Lock()
		devLog = append(devLog, entry)
		if len(devLog) > devMax {
			devLog = devLog[len(devLog)-devMax:]
		}
		devMu.Unlock()
		w.WriteHeader(http.StatusNoContent)

	case http.MethodGet:
		devMu.Lock()
		entries := make([]devEntry, len(devLog))
		copy(entries, devLog)
		devMu.Unlock()

		for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
			entries[i], entries[j] = entries[j], entries[i]
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)

	case http.MethodDelete:
		devMu.Lock()
		devLog = nil
		devMu.Unlock()
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func parseInt64(s string) int64 {
	var n int64
	fmt.Sscanf(s, "%d", &n)
	return n
}

func devPageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, devPageHTML)
}

var devPageHTML = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>DevTools</title>
<style>
*{box-sizing:border-box;margin:0;padding:0}
body{font:13px/1.4 sans-serif;background:#1e1e1e;color:#ccc;height:100vh;display:flex;flex-direction:column}
.tabs{display:flex;background:#2d2d2d;border-bottom:1px solid #444;flex-shrink:0}
.tab{padding:8px 16px;cursor:pointer;color:#999;border-bottom:2px solid transparent}
.tab.active{color:#fff;border-bottom-color:#4fc3f7;background:#333}
.content{flex:1;overflow-y:auto;padding:4px}
.entry{padding:4px 8px;border-bottom:1px solid #333;font:12px/1.4 monospace;white-space:pre-wrap;word-break:break-all}
.entry-error{color:#f48771}
.entry-network{color:#89ddff}
.entry .ts{color:#666;margin-right:8px}
.entry .url{color:#c792ea}
.entry .msg{color:#f48771}
.entry .ok{color:#aadd6c}
.entry .fail{color:#f48771}
.entry .meta{color:#666;font-size:11px}
.btn{float:right;padding:4px 10px;margin:4px;cursor:pointer;background:#444;border:none;color:#ccc;border-radius:3px}
.btn:hover{background:#555}
</style></head><body>
<script>
var loc=window.__ht_loc||navigator.language||'en-US';
var L={'pt-BR':{console:'Console',network:'Rede',noErrors:'Nenhum erro encontrado.',noNetwork:'Nenhuma requisi\u00e7\u00e3o capturada.',clear:'Limpar',title:'Ferramentas'},'es-ES':{console:'Consola',network:'Red',noErrors:'No se capturaron errores.',noNetwork:'No se capturaron solicitudes.',clear:'Limpiar',title:'Herramientas'}};
var lu=L[loc]||L[loc.substring(0,2)]||{console:'Console',network:'Network',noErrors:'No errors captured.',noNetwork:'No network requests captured.',clear:'Clear',title:'DevTools'};
document.title=lu.title;
document.write('<div class="tabs"><div class="tab active" onclick="switchTab(0)">'+lu.console+'</div><div class="tab" onclick="switchTab(1)">'+lu.network+'</div><button class="btn" onclick="clearLog()">'+lu.clear+'</button></div><div class="content" id="console"></div><div class="content" id="network" style="display:none"></div>');
var log=[];
function switchTab(i){document.querySelectorAll('.tab').forEach(function(t,j){t.className=j==i?'tab active':'tab'});document.getElementById('console').style.display=i==0?'':'none';document.getElementById('network').style.display=i==1?'':'none'}
function clearLog(){fetch('/api/dev/log',{method:'DELETE'}).then(function(){log=[];render()})}
function fetchLog(){fetch('/api/dev/log').then(function(r){return r.json()}).then(function(e){log=e;render()})}
function render(){var c=document.getElementById('console'),n=document.getElementById('network');c.innerHTML='';n.innerHTML='';var ec=0,nc=0;for(var i=0;i<log.length;i++){var e=log[i];var d=new Date(e.time).toLocaleTimeString();if(e.type==='error'){ec++;c.innerHTML+='<div class="entry entry-error"><span class="ts">'+d+'</span><span class="msg">'+esc(e.message)+'</span><br><span class="meta">'+esc(e.url)+'</span></div>'}else if(e.type==='network'){nc++;n.innerHTML+='<div class="entry entry-network"><span class="ts">'+d+'</span><span class="url">'+esc(e.url)+'</span><br><span class="meta">'+esc(e.method)+' '+(e.status?'<span class="'+(e.status>=200&&e.status<300?'ok':'fail')+'">'+e.status+'</span>':'')+(e.duration?' '+e.duration+'ms':'')+'</span></div>'}}if(ec===0)c.innerHTML='<div style="padding:8px;color:#666;font-style:italic">'+lu.noErrors+'</div>';if(nc===0)n.innerHTML='<div style="padding:8px;color:#666;font-style:italic">'+lu.noNetwork+'</div>'}
function esc(s){if(!s)return'';return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;')}
setInterval(fetchLog,1000);fetchLog();
</script></body></html>`

var allowedEditExts = map[string]bool{
	".html": true, ".css": true, ".js": true, ".json": true,
	".md": true, ".txt": true,
}

const maxEditableFileSize = 5 * 1024 * 1024 // 5MB limit for editable files

func isAllowedEditFile(filePath string) bool {
	ext := strings.ToLower(path.Ext(filePath))
	return allowedEditExts[ext]
}

func validateEditPath(filePath string) (string, error) {
	clean := path.Clean(filePath)
	if strings.Contains(clean, "..") {
		return "", fmt.Errorf("invalid path")
	}
	if path.IsAbs(clean) {
		base := smartphonePrefixAbs()
		if base == "" || !strings.HasPrefix(clean, base+"/") {
			return "", fmt.Errorf("invalid path")
		}
		if !isAllowedEditFile(clean) {
			return "", fmt.Errorf("file type not allowed for editing")
		}
		return clean, nil
	}
	absRoot := projectRoot()
	absFile, err := filepath.Abs(filepath.Join(rootDir, clean))
	if err != nil {
		return "", fmt.Errorf("invalid path: %v", err)
	}
	// Symlinks are never followed: a path is refused when any of its
	// components below the project root is a symlink.
	if err := ensureNoSymlink(absRoot, absFile); err != nil {
		return "", err
	}
	if !isAllowedEditFile(clean) {
		return "", fmt.Errorf("file type not allowed for editing")
	}
	return absFile, nil
}

// projectRoot returns the absolute project root (lexically, without
// resolving symlinks).
func projectRoot() string {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return filepath.Clean(rootDir)
	}
	return absRoot
}

// isSymlink reports whether a directory entry is a symbolic link.
func isSymlink(e os.DirEntry) bool {
	return e.Type()&os.ModeSymlink != 0
}

// ensureNoSymlink checks that target lies inside base and that none of its
// existing path components below base is a symbolic link. Following
// symlinks would let a link inside the project read or overwrite files
// anywhere on disk, so they are refused instead of resolved. Components
// that do not exist yet (a new file) are accepted.
func ensureNoSymlink(base, target string) error {
	base = filepath.Clean(base)
	target = filepath.Clean(target)
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("path outside allowed root")
	}
	if rel == "." {
		return nil
	}
	cur := base
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if part == "" || part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return fmt.Errorf("cannot stat path: %v", err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symbolic links are not allowed: %s", filepath.ToSlash(rel))
		}
	}
	return nil
}

func dirHasAllowedFiles(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") || isSymlink(e) {
			continue
		}
		if e.IsDir() {
			if name == ".git" || name == ".svn" || name == "node_modules" || name == "build" || name == "target" || name == ".cache" {
				continue
			}
			if dirHasAllowedFiles(filepath.Join(dir, name)) {
				return true
			}
		} else if isAllowedEditFile(name) {
			return true
		}
	}
	return false
}

func editorTreeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	basePath := r.URL.Query().Get("path")
	if basePath == "" {
		basePath = "."
	}
	clean := path.Clean(basePath)
	if strings.Contains(clean, "..") || path.IsAbs(clean) {
		http.Error(w, `[]`, http.StatusBadRequest)
		return
	}
	abs := filepath.Join(projectRoot(), clean)
	// Refuse symlinked directories (mirrors validateEditPath).
	if err := ensureNoSymlink(projectRoot(), abs); err != nil {
		http.Error(w, `[]`, http.StatusBadRequest)
		return
	}
	info, err := os.Lstat(abs)
	if err != nil || !info.IsDir() {
		http.Error(w, `[]`, http.StatusBadRequest)
		return
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		http.Error(w, `[]`, http.StatusInternalServerError)
		return
	}
	result := make([]map[string]interface{}, 0)
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") || isSymlink(e) {
			continue
		}
		if e.IsDir() {
			if !dirHasAllowedFiles(filepath.Join(abs, name)) {
				continue
			}
		} else if !isAllowedEditFile(name) {
			continue
		}
		relPath := path.Join(clean, name)
		item := map[string]interface{}{
			"name": name,
			"path": relPath,
			"dir":  e.IsDir(),
		}
		if !e.IsDir() {
			item["editable"] = true
		}
		result = append(result, item)
	}
	json.NewEncoder(w).Encode(result)
}

func editorReadHandler(w http.ResponseWriter, r *http.Request) {
	fileParam := r.URL.Query().Get("file")
	if fileParam == "" {
		http.Error(w, "missing file", http.StatusBadRequest)
		return
	}
	var absPath string
	if strings.HasPrefix(fileParam, ".ht_src_cache/") {
		absPath = filepath.Join(getCacheDir(), filepath.Base(fileParam))
		if err := ensureCacheDirPath(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := ensureNoSymlink(getCacheDir(), absPath); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		var err error
		absPath, err = validateEditPath(fileParam)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(data) > maxEditableFileSize {
		http.Error(w, fmt.Sprintf("file too large (%d bytes, limit %d)", len(data), maxEditableFileSize), http.StatusRequestEntityTooLarge)
		return
	}
	sessionID := r.Header.Get("X-HT-Session")
	fileLocksMu.Lock()
	fileLocks[fileParam] = sessionID
	fileLocksMu.Unlock()
	h := sha256.Sum256(data)
	hash := hex.EncodeToString(h[:])
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"content": string(data),
		"path":    fileParam,
		"locked":  false,
		"hash":    hash,
	})
}

func fileStatHandler(w http.ResponseWriter, r *http.Request) {
	fileParam := r.URL.Query().Get("file")
	if fileParam == "" {
		http.Error(w, "missing file", http.StatusBadRequest)
		return
	}
	var absPath string
	if strings.HasPrefix(fileParam, ".ht_src_cache/") {
		absPath = filepath.Join(getCacheDir(), filepath.Base(fileParam))
		if err := ensureCacheDirPath(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := ensureNoSymlink(getCacheDir(), absPath); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		var err error
		absPath, err = validateEditPath(fileParam)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	h := sha256.Sum256(data)
	hash := hex.EncodeToString(h[:])
	info, _ := os.Stat(absPath)
	var mtime int64
	if info != nil {
		mtime = info.ModTime().UnixMilli()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"path":  fileParam,
		"hash":  hash,
		"mtime": mtime,
		"size":  len(data),
	})
}

func editorSaveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Cap the body before ParseForm: content itself is limited to
	// maxEditableFileSize, so 1MB of form overhead on top is plenty.
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxEditableFileSize)+1024*1024)
	fileParam := r.FormValue("file")
	content := r.FormValue("content")
	if fileParam == "" {
		http.Error(w, "missing file", http.StatusBadRequest)
		return
	}
	absPath, err := validateEditPath(fileParam)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if len(content) > maxEditableFileSize {
		http.Error(w, fmt.Sprintf("content too large (%d bytes, limit %d)", len(content), maxEditableFileSize), http.StatusRequestEntityTooLarge)
		return
	}

	if strings.HasPrefix(fileParam, ".ht_src_cache/") {
		uuidStr := strings.TrimSuffix(filepath.Base(fileParam), ".json")
		if _, err := uuid.Parse(uuidStr); err != nil {
			http.Error(w, "invalid file", http.StatusBadRequest)
			return
		}
		cacheFile := filepath.Join(getCacheDir(), filepath.Base(fileParam))
		// Validate the cache path before committing to the database: a
		// symlinked or unreadable path must fail the save before any DB
		// change is made, not be silently logged afterwards.
		if err := ensureCacheDirPath(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := ensureNoSymlink(getCacheDir(), cacheFile); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := htSaveSourceFileToDB(uuidStr, []byte(content)); err != nil {
			log.Printf("ERROR saving source to DB: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(cacheFile, []byte(content), 0600); err != nil {
			log.Printf("ERROR writing cache file: %v", err)
			// The database save is already committed. Do not report the tab
			// as saved while its cache path is unreadable; tell the caller
			// what happened so it can retry or fall back to the database.
			http.Error(w, fmt.Sprintf("database save succeeded but cache file is unavailable: %v", err), http.StatusInternalServerError)
			return
		}
		rotateToken()
		h := sha256.Sum256([]byte(content))
		hash := hex.EncodeToString(h[:])
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-HT-Next-Token", currentToken())
		json.NewEncoder(w).Encode(map[string]string{"hash": hash})
		return
	}

	if err := validateSMGameSmile(content); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := validateHTTextFormat(content); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	content = adjustSMGameScores(content)

	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	addHistory(fileParam)
	rotateToken()
	h := sha256.Sum256([]byte(content))
	hash := hex.EncodeToString(h[:])
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-HT-Next-Token", currentToken())
	json.NewEncoder(w).Encode(map[string]string{"hash": hash})
}

// validateSMGameSmile rejects sm_game files that contain a content block with
// an empty "smile" field, so the save is never persisted for invalid content.
func validateSMGameSmile(content string) error {
	var data struct {
		Type    string `json:"type"`
		Content []struct {
			Smile string `json:"smile"`
		} `json:"content"`
	}
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		return nil
	}
	if data.Type != "sm_game" {
		return nil
	}
	var missing []string
	for i, block := range data.Content {
		if strings.TrimSpace(block.Smile) == "" {
			missing = append(missing, strconv.Itoa(i+1))
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("sm_game content blocks with empty smile: %s", strings.Join(missing, ", "))
	}
	return nil
}

// adjustSMGameScores sets score to 2 for any sm_game content block whose
// answer is non-null but score is still 1.
func adjustSMGameScores(content string) string {
	var data common.SMGameFile
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		return content
	}
	if data.Type != "sm_game" {
		return content
	}
	changed := false
	for i, block := range data.Content {
		if block.Answer != nil && block.Score == 1 {
			data.Content[i].Score = 2
			changed = true
		}
	}
	if !changed {
		return content
	}
	out, err := json.MarshalIndent(data, "", "   ")
	if err != nil {
		return content
	}
	return string(out) + "\n"
}

// validateHTTextFormat checks that every object with a "format" field
// (i.e. HTText objects) has a value of "html", "text", or "markdown".
func validateHTTextFormat(content string) error {
	var parsed interface{}
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil
	}
	var invalid []string
	var walk func(obj interface{}, path string)
	walk = func(obj interface{}, path string) {
		switch v := obj.(type) {
		case map[string]interface{}:
			if fmt, ok := v["format"].(string); ok {
				if fmt != "html" && fmt != "text" && fmt != "markdown" {
					invalid = append(invalid, path+": \""+fmt+"\"")
				}
			}
			for k, child := range v {
				if k != "format" {
					walk(child, path+"."+k)
				}
			}
		case []interface{}:
			for i, child := range v {
				walk(child, path+"["+strconv.Itoa(i)+"]")
			}
		}
	}
	walk(parsed, "")
	if len(invalid) > 0 {
		return fmt.Errorf("invalid format value in HTText object (allowed: html, text, markdown): %s", strings.Join(invalid, ", "))
	}
	return nil
}

func editorUnlockHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fileParam := r.FormValue("file")
	sessionID := r.Header.Get("X-HT-Session")
	if fileParam == "" || sessionID == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	fileLocksMu.Lock()
	if fileLocks[fileParam] == sessionID {
		delete(fileLocks, fileParam)
	}
	fileLocksMu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

var projectFiles map[string]bool

var (
	fileLocks   map[string]string
	fileLocksMu sync.Mutex
)

var editorLangs = []string{"en-US", "es-ES", "pt-BR"}

// pendingWrite is one file written while creating new content.
type pendingWrite struct {
	path   string
	data   []byte
	create bool // true: new file, must not exist yet; false: replace an existing file
}

// encodeJSONFile serializes v the way the project stores JSON (3-space
// indent, no HTML escaping, trailing newline, LF only).
func encodeJSONFile(v interface{}) ([]byte, error) {
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "   ")
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return []byte(b.String()), nil
}

// sameLineCount reports whether every file has the same number of lines, so
// all languages of a new content start structurally identical.
func sameLineCount(datas ...[]byte) bool {
	if len(datas) == 0 {
		return true
	}
	n := strings.Count(string(datas[0]), "\n")
	for _, d := range datas[1:] {
		if strings.Count(string(d), "\n") != n {
			return false
		}
	}
	return true
}

// replaceFileAtomic writes data to a temporary file in the same directory
// and renames it over dst, so readers never see a half-written file. The
// original permissions are kept.
func replaceFileAtomic(dst string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(dst), "."+filepath.Base(dst)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

// commitWrites writes every pending file or none of them. New files are
// created first (O_EXCL, never through a symlink); existing files (indexes)
// are replaced only after all new files exist. On failure everything done so
// far is undone. The returned rollback undoes a successful commit, for
// failures in later steps (e.g. the sources database).
func commitWrites(writes []pendingWrite) (func(), error) {
	root := projectRoot()
	seen := make(map[string]bool, len(writes))
	for _, pw := range writes {
		if seen[pw.path] {
			return nil, fmt.Errorf("file written twice: %s", pw.path)
		}
		seen[pw.path] = true
		if err := ensureNoSymlink(root, pw.path); err != nil {
			return nil, err
		}
	}

	var created []string
	type backup struct {
		path    string
		data    []byte // original contents, before this commit
		mode    os.FileMode
		written []byte // contents written by this commit
	}
	var replaced []backup
	rollback := func() {
		for i := len(replaced) - 1; i >= 0; i-- {
			b := replaced[i]
			// Only restore a file that still matches what this commit wrote.
			// Another writer may have saved a successful change since then;
			// overwriting it would erase that save.
			cur, err := os.ReadFile(b.path)
			if err != nil {
				log.Printf("ERROR rollback: cannot read %s: %v", b.path, err)
				continue
			}
			if !bytes.Equal(cur, b.written) {
				log.Printf("ERROR rollback: %s changed since this write (conflict), leaving it untouched", b.path)
				continue
			}
			if err := replaceFileAtomic(b.path, b.data, b.mode); err != nil {
				log.Printf("ERROR rollback: cannot restore %s: %v", b.path, err)
			}
		}
		for _, f := range created {
			os.Remove(f)
		}
	}

	for _, pw := range writes {
		if !pw.create {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(pw.path), 0755); err != nil {
			rollback()
			return nil, err
		}
		fp, err := os.OpenFile(pw.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			rollback()
			if os.IsExist(err) {
				return nil, fmt.Errorf("file already exists: %s", pw.path)
			}
			return nil, err
		}
		created = append(created, pw.path)
		if _, err := fp.Write(pw.data); err != nil {
			fp.Close()
			rollback()
			return nil, err
		}
		if err := fp.Close(); err != nil {
			rollback()
			return nil, err
		}
	}

	for _, pw := range writes {
		if pw.create {
			continue
		}
		info, err := os.Lstat(pw.path)
		if err != nil || !info.Mode().IsRegular() {
			rollback()
			return nil, fmt.Errorf("cannot update %s: not a regular file", pw.path)
		}
		orig, err := os.ReadFile(pw.path)
		if err != nil {
			rollback()
			return nil, err
		}
		if err := replaceFileAtomic(pw.path, pw.data, info.Mode().Perm()); err != nil {
			rollback()
			return nil, err
		}
		replaced = append(replaced, backup{path: pw.path, data: orig, mode: info.Mode().Perm(), written: pw.data})
	}
	return rollback, nil
}

// feedWrites prepares the "sbFeed" link update of lang/<lang>/index.json in
// every language. Languages whose index has no sbFeed entry are skipped.
func feedWrites(pageType string, arg string, displayName string) ([]pendingWrite, error) {
	safeName := escapeHTMLText(clampLen(displayName, 512))
	link := fmt.Sprintf(`<a href="?page=%s&arg=%s" onclick="htLoadPage('%s','html', '%s', false); return false;">%s</a>`, pageType, arg, pageType, arg, safeName)
	var writes []pendingWrite
	for _, lang := range editorLangs {
		idxPath := filepath.Join(projectRoot(), "lang", lang, "index.json")
		data, err := os.ReadFile(idxPath)
		if err != nil {
			// Failing to read an index is a creation error, not a reason to
			// silently skip that locale and leave its feed link stale.
			return nil, fmt.Errorf("cannot read index %s: %w", idxPath, err)
		}
		var idx indexFile
		if err := json.Unmarshal(data, &idx); err != nil {
			return nil, fmt.Errorf("invalid index %s: %v", idxPath, err)
		}
		found := false
		for i := range idx.Content {
			if idx.Content[i].ID == "sbFeed" {
				idx.Content[i].HTMLValue = link
				found = true
				break
			}
		}
		if !found {
			continue
		}
		out, err := encodeJSONFile(idx)
		if err != nil {
			return nil, err
		}
		writes = append(writes, pendingWrite{path: idxPath, data: out})
	}
	return writes, nil
}

// indexContainsID reports whether the serialized index lists id.
func indexContainsID(data []byte, id string) bool {
	return strings.Contains(string(data), `"`+id+`"`)
}

// classIndexListContainsID reports whether id appears in a content list the
// renderer actually draws as a class_content group list. Finding the id
// anywhere in the serialized index is not enough: the trailing last-group
// block of first_steps.json, for example, has no value_type/page and is not
// rendered as a class list.
func classIndexListContainsID(idx common.ClassIdx, id string) bool {
	for _, c := range idx.Content {
		if c.ValueType != "group-list" || c.Page != "class_content" {
			continue
		}
		for _, v := range c.Value {
			if v.ID == id {
				return true
			}
		}
	}
	return false
}

// addClassToIdx inserts the new class into the last content entry when that
// entry is already a class_content group list (the usual case). Otherwise it
// uses the last compatible list before it - for First Steps, the
// class-around-world group-list preceding the final last-group block.
func addClassToIdx(idx *common.ClassIdx, id string) error {
	last := len(idx.Content) - 1
	if last >= 0 && idx.Content[last].ValueType == "group-list" && idx.Content[last].Page == "class_content" {
		common.HTAddNewClassToIdx(idx, id)
		return nil
	}
	target := -1
	for i := range idx.Content {
		c := &idx.Content[i]
		if c.ValueType == "group-list" && c.Page == "class_content" && len(c.Value) > 0 {
			target = i
		}
	}
	if target < 0 {
		return fmt.Errorf("index has no class_content group-list")
	}
	afterID := idx.Content[target].Value[len(idx.Content[target].Value)-1].ID
	common.HTAddNewClassToIdxAfter(idx, id, afterID)
	return nil
}

// jsWrite prepares js/<uuid>.js as a copy of src/js/ht_classes.js.
func jsWrite(strID string) (pendingWrite, error) {
	jsSrc := filepath.Join(projectRoot(), "src", "js", "ht_classes.js")
	if err := ensureNoSymlink(projectRoot(), jsSrc); err != nil {
		return pendingWrite{}, err
	}
	data, err := os.ReadFile(jsSrc)
	if err != nil {
		return pendingWrite{}, fmt.Errorf("cannot read %s: %v", jsSrc, err)
	}
	return pendingWrite{path: filepath.Join(projectRoot(), "js", strID+".js"), data: data, create: true}, nil
}

// readTemplate reads a JSON template from src/json into v.
func readTemplate(name string, v interface{}) error {
	tplPath := filepath.Join(projectRoot(), "src", "json", name)
	if err := ensureNoSymlink(projectRoot(), tplPath); err != nil {
		return err
	}
	data, err := os.ReadFile(tplPath)
	if err != nil {
		return fmt.Errorf("cannot read template: %v", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("invalid template: %v", err)
	}
	return nil
}

// finishCreate commits the prepared files, then registers the new uuid in
// the sources database. Either everything is created or nothing is.
func finishCreate(w http.ResponseWriter, tag string, strID string, desc string, writes []pendingWrite) {
	rollback, err := commitWrites(writes)
	if err != nil {
		log.Printf("ERROR %s: %v", tag, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := htInsertSourceFileEntry(strID, desc); err != nil {
		rollback()
		log.Printf("ERROR %s: insert source entry: %v", tag, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rotateToken()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-HT-Next-Token", currentToken())
	json.NewEncoder(w).Encode(map[string]string{"uuid": strID})
}

type indexContentItem struct {
	ID        string `json:"id"`
	Value     string `json:"value,omitempty"`
	HTMLValue string `json:"html_value,omitempty"`
}

type indexFile struct {
	Title   string             `json:"title"`
	Header  string             `json:"header"`
	Content []indexContentItem `json:"content"`
}

type historyEntry struct {
	Path        string `json:"path"`
	DisplayName string `json:"displayName"`
}

func htInsertSourceFileEntry(fileID string, description string) error {
	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return fmt.Errorf("database not found: %s", dbPath)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	_, err = db.Exec(`INSERT OR IGNORE INTO files (fil_id, fil_desc) VALUES (?, ?)`, fileID, description)
	if err != nil {
		return fmt.Errorf("failed to insert file entry: %w", err)
	}

	return nil
}

func createClassHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	className := r.FormValue("className")
	if className == "" {
		http.Error(w, "missing className", http.StatusBadRequest)
		return
	}
	if !isValidIndexName(className) {
		http.Error(w, "invalid className", http.StatusBadRequest)
		return
	}
	strID := uuid.New().String()
	ts := common.HTUpdateTimestamp()

	var tpl common.ClassTemplateFile
	if err := readTemplate("class_template.json", &tpl); err != nil {
		log.Printf("ERROR createClass: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(tpl.Sources) == 0 || len(tpl.Scripts) == 0 || len(tpl.Index) == 0 || len(tpl.LastUpdate) == 0 || len(tpl.Authors) == 0 || len(tpl.Reviewers) == 0 {
		http.Error(w, "invalid template: missing required arrays", http.StatusInternalServerError)
		return
	}
	common.HTSetDefaultClassTemplateValues(&tpl, strID, className)
	tpl.LastUpdate[0] = ts
	// The same content is created for every language.
	content, err := encodeJSONFile(tpl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var contentWrites, indexWrites []pendingWrite
	for _, lang := range editorLangs {
		contentWrites = append(contentWrites, pendingWrite{path: filepath.Join(projectRoot(), "lang", lang, strID+".json"), data: content, create: true})

		idxPath := filepath.Join(projectRoot(), "lang", lang, className+".json")
		if err := ensureNoSymlink(projectRoot(), idxPath); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		idxData, err := os.ReadFile(idxPath)
		if err != nil {
			log.Printf("ERROR createClass: cannot read index %s: %v", idxPath, err)
			http.Error(w, fmt.Sprintf("cannot read index %s: %v", idxPath, err), http.StatusInternalServerError)
			return
		}
		var idx common.ClassIdx
		if err := json.Unmarshal(idxData, &idx); err != nil {
			http.Error(w, fmt.Sprintf("invalid index %s: %v", idxPath, err), http.StatusInternalServerError)
			return
		}
		if len(idx.LastUpdate) == 0 {
			idx.LastUpdate = []string{ts}
		}
		if err := addClassToIdx(&idx, strID); err != nil {
			http.Error(w, fmt.Sprintf("index %s: %v", idxPath, err), http.StatusInternalServerError)
			return
		}
		idx.LastUpdate[0] = ts
		out, err := encodeJSONFile(idx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !classIndexListContainsID(idx, strID) {
			http.Error(w, fmt.Sprintf("index %s has no renderer-compatible class list to add the new entry to", idxPath), http.StatusInternalServerError)
			return
		}
		indexWrites = append(indexWrites, pendingWrite{path: idxPath, data: out})
	}

	js, err := jsWrite(strID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	feed, err := feedWrites("class_content", strID, className)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writes := append(contentWrites, js)
	writes = append(writes, indexWrites...)
	writes = append(writes, feed...)
	finishCreate(w, "createClass", strID, className, writes)
}

func createFamilyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	strID := uuid.New().String()
	ts := common.HTUpdateTimestamp()

	var contentWrites, indexWrites []pendingWrite
	var contents [][]byte
	for _, lang := range editorLangs {
		// Fresh template per language so nothing leaks between languages.
		var family common.Family
		if err := readTemplate("family_template.json", &family); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(family.Sources) == 0 || len(family.Scripts) == 0 || len(family.LastUpdate) == 0 {
			http.Error(w, "invalid template: missing required arrays", http.StatusInternalServerError)
			return
		}
		common.HTNewFamilySetDefaultValues(&family, lang, strID)
		family.LastUpdate[0] = ts
		content, err := encodeJSONFile(family)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		contents = append(contents, content)
		contentWrites = append(contentWrites, pendingWrite{path: filepath.Join(projectRoot(), "lang", lang, strID+".json"), data: content, create: true})

		idxPath := filepath.Join(projectRoot(), "lang", lang, "families.json")
		if err := ensureNoSymlink(projectRoot(), idxPath); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		idxData, err := os.ReadFile(idxPath)
		if err != nil {
			http.Error(w, fmt.Sprintf("cannot read index %s: %v", idxPath, err), http.StatusInternalServerError)
			return
		}
		var idx common.IdxFamily
		if err := json.Unmarshal(idxData, &idx); err != nil {
			http.Error(w, fmt.Sprintf("invalid index %s: %v", idxPath, err), http.StatusInternalServerError)
			return
		}
		if len(idx.LastUpdate) == 0 {
			idx.LastUpdate = []string{ts}
		}
		common.HTAddNewFamilyToIdx(&idx, strID, lang)
		idx.LastUpdate[0] = ts
		out, err := encodeJSONFile(idx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !indexContainsID(out, strID) {
			http.Error(w, fmt.Sprintf("index %s has no content list to add the new entry to", idxPath), http.StatusInternalServerError)
			return
		}
		indexWrites = append(indexWrites, pendingWrite{path: idxPath, data: out})
	}
	if !sameLineCount(contents...) {
		http.Error(w, "generated family files differ in structure between languages", http.StatusInternalServerError)
		return
	}

	js, err := jsWrite(strID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	feed, err := feedWrites("tree", strID, strID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writes := append(contentWrites, js)
	writes = append(writes, indexWrites...)
	writes = append(writes, feed...)
	finishCreate(w, "createFamily", strID, strID, writes)
}

func createSmartphoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	strID := uuid.New().String()

	var tpl common.SMGameFile
	if err := readTemplate("scientific_method_game_template.json", &tpl); err != nil {
		log.Printf("ERROR createSmartphone: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tpl.Title = ""
	tpl.Index = ""
	tpl.Sources = []string{strID}
	tpl.License = []string{"SPDX-License-Identifier: GPL-3.0-or-later"}
	tpl.LastUpdate = []string{common.HTUpdateTimestamp()}
	tpl.Authors = ""
	tpl.Reviewers = ""
	tpl.Version = 1
	tpl.Type = "sm_game"
	tpl.Content = []common.SMGameContent{}
	tpl.Levels = []common.SMGameLevel{}
	tpl.DateTime = []common.HTDate{}

	// The same content is created for every language.
	content, err := encodeJSONFile(tpl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var writes []pendingWrite
	for _, lang := range editorLangs {
		writes = append(writes, pendingWrite{path: filepath.Join(smartphoneDirForLang(lang), strID+".json"), data: content, create: true})
	}
	finishCreate(w, "createSmartphone", strID, strID, writes)
}

func gitStatusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	type changeEntry struct {
		Path   string `json:"path"`
		Status string `json:"status"`
		Staged bool   `json:"staged"`
	}
	files := make([]changeEntry, 0)
	repo, err := git.PlainOpen(rootDir)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"files": files, "error": fmt.Sprintf("PlainOpen: %v", err)})
		return
	}
	tree, err := repo.Worktree()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"files": files, "error": fmt.Sprintf("Worktree: %v", err)})
		return
	}
	status, err := tree.Status()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"files": files, "error": fmt.Sprintf("Status: %v", err)})
		return
	}
	for path, fs := range status {
		if fs.Worktree == git.Deleted || fs.Staging == git.Deleted {
			continue
		}
		if !isAllowedEditFile(path) {
			continue
		}
		var st string
		staged := false
		switch {
		case fs.Staging != git.Untracked:
			st = string(fs.Staging)
			staged = true
		case fs.Worktree != git.Untracked:
			st = string(fs.Worktree)
		default:
			st = "??"
		}
		files = append(files, changeEntry{
			Path:   path,
			Status: st,
			Staged: staged,
		})
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"files": files})
}

var (
	sessionMu    sync.Mutex
	optionsMu    sync.Mutex
	historyMu    sync.Mutex
	sessionFile  string
	dataDir      string
	optionsFile  string
	historyFile  string
	savedOptions optionsData
)

type optionsData struct {
	Lang             string `json:"lang"`
	Port             string `json:"port"`
	TLSCert          string `json:"tls_cert"`
	TLSKey           string `json:"tls_key"`
	OpenNewFiles     bool   `json:"open_new_files"`
	Design           string `json:"design"`
	MyName           string `json:"my_name"`
	SmartphonePrefix string `json:"smartphone_prefix"`
	ImagesPath       string `json:"images_path"`
}

func initDataDir() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Printf("Warning: cannot get home directory: %v", err)
		dataDir = ""
		return
	}
	switch runtime.GOOS {
	case "windows":
		dataDir = filepath.Join(home, "HistoryTracers")
	default:
		dataDir = filepath.Join(home, ".config", "HistoryTracers")
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		log.Printf("Warning: cannot create data directory %s: %v", dataDir, err)
		dataDir = ""
		return
	}
	// Tighten permissions on pre-existing directories (session/options
	// files contain local paths): ignore errors on shared systems.
	_ = os.Chmod(dataDir, 0700)
	if dataDir != "" {
		sessionFile = filepath.Join(dataDir, "session.json")
		optionsFile = filepath.Join(dataDir, "editor_options.json")
		historyFile = filepath.Join(dataDir, "history.json")
	}
}

func getCacheDir() string {
	if dataDir != "" {
		return filepath.Join(dataDir, ".ht_src_cache")
	}
	return filepath.Join(rootDir, ".ht_src_cache")
}

// ensureCacheDirPath checks the .ht_src_cache directory from its trusted
// parent (dataDir or the project root) so a symlinked cache directory cannot
// redirect reads and writes. A cache directory that does not exist yet is
// allowed: ensureNoSymlink accepts missing components during ordinary setup.
func ensureCacheDirPath() error {
	cacheDir := getCacheDir()
	return ensureNoSymlink(filepath.Dir(cacheDir), cacheDir)
}

func readEditorOptions() optionsData {
	if optionsFile == "" {
		return optionsData{}
	}
	b, err := os.ReadFile(optionsFile)
	if err != nil {
		return optionsData{}
	}
	var data optionsData
	if err := json.Unmarshal(b, &data); err != nil {
		return optionsData{}
	}
	validateEditorOptions(&data)
	return data
}

func writeEditorOptions(data optionsData) {
	if optionsFile == "" {
		return
	}
	validateEditorOptions(&data)
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	os.WriteFile(optionsFile, b, 0600)
}

func validateEditorOptions(data *optionsData) {
	if !validEditorLangs[data.Lang] {
		data.Lang = ""
	}
	if data.Port != "" {
		if p, err := strconv.Atoi(strings.TrimSpace(data.Port)); err != nil || p < 1 || p > 65535 {
			data.Port = ""
		} else {
			data.Port = strconv.Itoa(p)
		}
	}
	data.TLSCert = sanitizeLabelPath(clampLen(data.TLSCert, 1024))
	data.TLSKey = sanitizeLabelPath(clampLen(data.TLSKey, 1024))
	data.MyName = clampLen(data.MyName, 128)
	if !validEditorDesigns[data.Design] {
		data.Design = ""
	}
	if (data.TLSCert != "") != (data.TLSKey != "") {
		data.TLSCert = ""
		data.TLSKey = ""
	}
	data.SmartphonePrefix = normalizeSmartphonePrefix(data.SmartphonePrefix)
	data.ImagesPath = normalizeImagesPath(data.ImagesPath)
}

func normalizeImagesPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "." {
		return ""
	}
	p = clampLen(p, 1024)
	if strings.ContainsAny(p, "<>\"'`\n\r\x00") {
		return ""
	}
	if strings.Contains(p, "..") {
		return ""
	}
	return p
}

func getImagesRoot() string {
	optionsMu.Lock()
	imagesPath := savedOptions.ImagesPath
	optionsMu.Unlock()
	p := strings.TrimSpace(imagesPath)
	if p == "" {
		return filepath.Join(rootDir, "images")
	}
	clean := filepath.Clean(p)
	// Treat "/images" as web path alias for local images directory
	if clean == "/images" || clean == "images" {
		return filepath.Join(rootDir, "images")
	}
	if filepath.IsAbs(p) {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return filepath.Clean(p)
		}
		if filepath.IsAbs(clean) && clean == "/images" {
			return filepath.Join(rootDir, "images")
		}
		// If absolute path does not exist as directory, fallback to local for web prefix "/images"
		if strings.HasPrefix(p, "/") {
			// Check if p is exactly "/images" or starts with "/images/" but filesystem not exists -> fallback
			// Use local to avoid empty listing for web path.
			if p == "/images" || strings.HasPrefix(p, "/images/") {
				return filepath.Join(rootDir, "images")
			}
		}
		return filepath.Clean(p)
	}
	// relative path - check existence
	candidate := filepath.Join(rootDir, filepath.Clean(p))
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	// If relative does not exist and is "images", fallback to local
	if clean == "images" {
		return filepath.Join(rootDir, "images")
	}
	return candidate
}

func normalizeSmartphonePrefix(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "." {
		return ""
	}
	p = clampLen(p, 256)
	if strings.ContainsAny(p, "<>\"'`\n\r\x00") {
		return ""
	}
	if strings.Contains(p, "..") {
		return ""
	}
	// Absolute prefixes would let file creation escape the project root;
	// the prefix is documented as a relative segment (e.g. MYSMARTPHONE).
	if filepath.IsAbs(p) || path.IsAbs(p) {
		return ""
	}
	p = strings.Trim(p, "/\\")
	p = filepath.ToSlash(p)
	if p == "" || p == "." {
		return ""
	}
	clean := path.Clean(p)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return ""
	}
	return clean
}

func smartphoneDirForLang(lang string) string {
	optionsMu.Lock()
	prefix := normalizeSmartphonePrefix(savedOptions.SmartphonePrefix)
	optionsMu.Unlock()
	return filepath.Join(projectRoot(), prefix, "src", "smartphone", lang)
}

func smartphonePrefixAbs() string {
	return ""
}

type sessionTab struct {
	Path      string `json:"path"`
	CursorPos int    `json:"cursorPos"`
	ScrollPos int    `json:"scrollPos"`
}

func loadSession() []sessionTab {
	if sessionFile == "" {
		return nil
	}
	sessionMu.Lock()
	defer sessionMu.Unlock()
	b, err := os.ReadFile(sessionFile)
	if err != nil {
		return nil
	}
	var tabs []sessionTab
	if err := json.Unmarshal(b, &tabs); err != nil {
		log.Printf("Warning: corrupt session file: %v", err)
		return nil
	}
	// Filter out tabs whose paths are no longer valid
	valid := tabs[:0]
	for _, t := range tabs {
		if _, err := validateEditPath(t.Path); err == nil {
			valid = append(valid, t)
		}
	}
	return valid
}

func saveSession(tabs []sessionTab) {
	if sessionFile == "" {
		return
	}
	sessionMu.Lock()
	defer sessionMu.Unlock()
	b, err := json.Marshal(tabs)
	if err != nil {
		log.Printf("Warning: cannot marshal session: %v", err)
		return
	}
	if err := os.WriteFile(sessionFile, b, 0600); err != nil {
		log.Printf("Warning: cannot write session: %v", err)
	}
}

func sessionHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		tabs := loadSession()
		if tabs == nil {
			tabs = []sessionTab{}
		}
		json.NewEncoder(w).Encode(tabs)
	case http.MethodPost:
		// Tabs are tiny (path + two ints); 1MB is generous and bounds
		// a malformed or hostile session payload.
		r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
		var tabs []sessionTab
		if err := json.NewDecoder(r.Body).Decode(&tabs); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		saveSession(tabs)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func loadHistory() []string {
	if historyFile == "" {
		return nil
	}
	historyMu.Lock()
	defer historyMu.Unlock()
	b, err := os.ReadFile(historyFile)
	if err != nil {
		return nil
	}
	var history []string
	if err := json.Unmarshal(b, &history); err != nil {
		return nil
	}
	return history
}

func addHistory(path string) {
	if historyFile == "" {
		return
	}
	if _, err := validateEditPath(path); err != nil {
		return
	}
	historyMu.Lock()
	defer historyMu.Unlock()
	b, err := os.ReadFile(historyFile)
	var history []string
	if err == nil {
		_ = json.Unmarshal(b, &history)
	}
	var newHistory []string
	for _, p := range history {
		if p != path {
			newHistory = append(newHistory, p)
		}
	}
	newHistory = append([]string{path}, newHistory...)
	if len(newHistory) > 20 {
		newHistory = newHistory[:20]
	}
	b, err = json.Marshal(newHistory)
	if err != nil {
		return
	}
	os.WriteFile(historyFile, b, 0600)
}

func getDisplayName(path string) string {
	absPath, err := validateEditPath(path)
	if err != nil {
		return filepath.Base(path)
	}
	if !strings.HasSuffix(strings.ToLower(absPath), ".json") {
		return filepath.Base(path)
	}
	b, err := os.ReadFile(absPath)
	if err != nil {
		return path
	}
	var data map[string]interface{}
	if err := json.Unmarshal(b, &data); err != nil {
		return path
	}
	if header, ok := data["header"]; ok {
		if s, ok := header.(string); ok && s != "" {
			return s
		}
	}
	if title, ok := data["title"]; ok {
		if s, ok := title.(string); ok && s != "" {
			return s
		}
	}
	return path
}

func historyHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		history := loadHistory()
		if history == nil {
			history = []string{}
		}
		entries := make([]historyEntry, len(history))
		for i, p := range history {
			entries[i] = historyEntry{
				Path:        p,
				DisplayName: getDisplayName(p),
			}
		}
		json.NewEncoder(w).Encode(entries)
	case http.MethodPost:
		fileParam := r.FormValue("file")
		if fileParam == "" {
			http.Error(w, "missing file", http.StatusBadRequest)
			return
		}
		addHistory(fileParam)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func optionsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(readEditorOptions())
	case http.MethodPost:
		data := readEditorOptions()
		if v := r.FormValue("lang"); v != "" && validEditorLangs[v] {
			data.Lang = v
		}
		if v := r.FormValue("port"); v != "" {
			if p, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && p >= 1 && p <= 65535 {
				data.Port = strconv.Itoa(p)
			}
		}
		if v := r.FormValue("tls_cert"); v != "" {
			data.TLSCert = sanitizeLabelPath(clampLen(v, 1024))
		} else if _, ok := r.Form["tls_cert"]; ok {
			data.TLSCert = ""
		}
		if v := r.FormValue("tls_key"); v != "" {
			data.TLSKey = sanitizeLabelPath(clampLen(v, 1024))
		} else if _, ok := r.Form["tls_key"]; ok {
			data.TLSKey = ""
		}
		if v := r.FormValue("open_new_files"); v != "" {
			data.OpenNewFiles = v == "true" || v == "on" || v == "1"
		}
		if v := r.FormValue("design"); v != "" && validEditorDesigns[v] {
			data.Design = v
		}
		if v := r.FormValue("my_name"); v != "" {
			data.MyName = clampLen(v, 128)
		} else if _, ok := r.Form["my_name"]; ok {
			data.MyName = ""
		}
		if v := r.FormValue("smartphone_prefix"); v != "" {
			data.SmartphonePrefix = normalizeSmartphonePrefix(v)
		} else if _, ok := r.Form["smartphone_prefix"]; ok {
			data.SmartphonePrefix = ""
		}
		if v := r.FormValue("images_path"); v != "" {
			data.ImagesPath = normalizeImagesPath(v)
		} else if _, ok := r.Form["images_path"]; ok {
			data.ImagesPath = ""
		}
		validateEditorOptions(&data)
		writeEditorOptions(data)
		optionsMu.Lock()
		savedOptions = data
		optionsMu.Unlock()
		rotateToken()
		w.Header().Set("X-HT-Next-Token", currentToken())
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func importViewerOptionsHandler(w http.ResponseWriter, r *http.Request) {
	if dataDir == "" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"lang": "", "port": ""})
		return
	}
	viewerFile := filepath.Join(dataDir, "options.bin")
	var viewerLang, viewerPort string
	f, err := os.Open(viewerFile)
	if err == nil {
		defer f.Close()
		dec := gob.NewDecoder(f)
		var v struct {
			Lang string
			Port string
		}
		if err := dec.Decode(&v); err == nil {
			viewerLang = v.Lang
			viewerPort = v.Port
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"lang": viewerLang, "port": viewerPort})
}

func optionsPageHandler(w http.ResponseWriter, r *http.Request) {
	data := readEditorOptions()
	curLang := data.Lang
	if curLang == "" {
		curLang = "en-US"
	}
	// Re-validate everything that flows into the HTML/JS sink below.
	// readEditorOptions already validates, but explicit checks here make the
	// safety local to this handler and visible to static analysis.
	if !validEditorLangs[curLang] {
		curLang = "en-US"
	}
	curPort := data.Port
	if curPort != "" {
		if p, err := strconv.Atoi(strings.TrimSpace(curPort)); err != nil || p < 1 || p > 65535 {
			curPort = ""
		} else {
			curPort = strconv.Itoa(p)
		}
	}
	curTLSCert := sanitizeLabelPath(data.TLSCert)
	curTLSKey := sanitizeLabelPath(data.TLSKey)
	openNewFiles := data.OpenNewFiles
	curDesign := data.Design
	if !validEditorDesigns[curDesign] {
		curDesign = "default"
	}
	curSmartphonePrefix := normalizeSmartphonePrefix(data.SmartphonePrefix)
	curImagesPath := normalizeImagesPath(data.ImagesPath)
	defaultTLSDir := "/etc/historytracers/"
	if runtime.GOOS == "windows" {
		defaultTLSDir = "C:\\ProgramData\\historytracers\\"
	}

	// All JS string values are JSON-encoded (see jsString) so quotes,
	// backslashes and </script> sequences cannot break out of the literal.
	langJS := jsString(curLang)
	portJS := jsString(curPort)
	tlsCertJS := jsString(curTLSCert)
	tlsKeyJS := jsString(curTLSKey)
	certDirJS := jsString(defaultTLSDir)
	openNewFilesJS := jsString(fmt.Sprint(openNewFiles))
	designJS := jsString(curDesign)
	smartphonePrefixJS := jsString(curSmartphonePrefix)
	imagesPathJS := jsString(curImagesPath)
	tokenJSVal := jsString(currentToken())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>HistoryTracers Editor Config</title>
<script>window.__ht_token=%s;</script>
<style>
*{box-sizing:border-box}
body{font-family:verdana,arial,helvetica;margin:20px;background:#f5f5f5;color:#333}
h2{color:#333;margin-bottom:16px}
.form-group{margin-bottom:14px}
label{display:block;font-weight:bold;margin-bottom:3px;color:#555;font-size:13px}
select,input[type=number]{width:280px;padding:5px 8px;border:1px solid #ccc;border-radius:3px;font:13px/1.4 sans-serif;background:#fff}
select{height:30px}
.btn{padding:7px 20px;background:#555;color:#fff;border:none;border-radius:3px;cursor:pointer;font:13px/1.4 sans-serif;margin-top:6px}
.btn:hover{background:#333}
.status{margin-top:10px;font-size:13px;color:#080}
.error{color:#c00}
.back{margin-top:20px;font-size:13px}
.back a{color:#06c;text-decoration:none}
.back a:hover{text-decoration:underline}
</style></head><body>
<script>
var lang=%s;
var portVal=%s;
var tlsCertVal=%s;
var tlsKeyVal=%s;
var certDir=%s;
var token=window.__ht_token||'';
var openNewFiles=%s;
var curDesign=%s;
var smartphonePrefixVal=%s;
var imagesPathVal=%s;
function escAttr(s){return String(s==null?'':s).replace(/&/g,'&amp;').replace(/"/g,'&quot;').replace(/</g,'&lt;').replace(/>/g,'&gt;')}
function escHtml(s){return String(s==null?'':s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;')}
var L={};
L['pt-BR']={title:'Configura\u00e7\u00e3o',langLabel:'Idioma',listenLabel:'Porta',tlsLabel:'Certificado TLS',tlsKeyLabel:'Chave TLS',tlsNote:'Rein\u00edcio necess\u00e1rio para aplicar',apply:'Aplicar',saved:'Configura\u00e7\u00f5es salvas!',err:'Erro ao salvar: ',back:'\u00ab Voltar',importViewer:'Importar do Viewer',imported:'Prefer\u00eancias importadas!',openNewFilesLabel:'Abrir novos arquivos',designLabel:'Design',designDefault:'Padr\u00e3o',designLight:'Claro',smartphonePrefixLabel:'Prefixo do caminho Smartphone',smartphonePrefixNote:'Prefixa o caminho padr\u00e3o src/smartphone. Por exemplo, MYSMARTPHONE.',imagesPathLabel:'Caminho das imagens',imagesPathNote:'Caminho completo para /images. Deixe vazio para usar o diret\u00f3rio local images/. Exemplo: /images ou /home/user/images'};
L['es-ES']={title:'Configuraci\u00f3n',langLabel:'Idioma',listenLabel:'Puerto',tlsLabel:'Certificado TLS',tlsKeyLabel:'Clave TLS',tlsNote:'Reinicio necesario para aplicar',apply:'Aplicar',saved:'\u00a1Configuraci\u00f3n guardada!',err:'Error al guardar: ',back:'\u00ab Volver',importViewer:'Importar del Viewer',imported:'\u00a1Preferencias importadas!',openNewFilesLabel:'Abrir nuevos archivos',designLabel:'Dise\u00f1o',designDefault:'Predeterminado',designLight:'Claro',smartphonePrefixLabel:'Prefijo de ruta Smartphone',smartphonePrefixNote:'Prefija la ruta predeterminada src/smartphone. Por ejemplo, MYSMARTPHONE.',imagesPathLabel:'Ruta de im\u00e1genes',imagesPathNote:'Ruta completa a /images. Dejar vac\u00edo para usar el directorio local images/. Ejemplo: /images o /home/user/images'};
L['en-US']={title:'Configuration',langLabel:'Language',listenLabel:'Listen port',tlsLabel:'TLS Certificate',tlsKeyLabel:'TLS Key',tlsNote:'Restart required to apply',apply:'Apply',saved:'Configuration saved!',err:'Error saving: ',back:'\u00ab Go back',importViewer:'Import from Viewer',imported:'Preferences imported!',openNewFilesLabel:'Open new files',designLabel:'Design',designDefault:'Default',designLight:'Light',smartphonePrefixLabel:'Smartphone path prefix',smartphonePrefixNote:'Prefixes the default path src/smartphone. For example, MYSMARTPHONE.',imagesPathLabel:'Images path',imagesPathNote:'Whole path to /images. Leave empty for local images/ directory. Example: /images or /home/user/images'};
var l=L[lang]||L[lang.substring(0,2)]||L['en-US'];
document.title=l.title;

var langNames={'en-US':'English (US)','pt-BR':'Portugu\u00eas (BR)','es-ES':'Espa\u00f1ol (ES)'};
var langs=['en-US','pt-BR','es-ES'];

var html='<h2>'+l.title+'</h2>';
html+='<div class="form-group"><label>'+l.langLabel+'</label><select id="opt_lang">';
for(var i=0;i<langs.length;i++){html+='<option value="'+langs[i]+'"'+(langs[i]===lang?' selected':'')+'>'+(langNames[langs[i]]||langs[i])+'</option>'}
html+='</select></div>';
html+='<div class="form-group"><label>'+l.listenLabel+'</label><input type="number" id="opt_port" min="1" max="65535" placeholder="0" value="'+escAttr(portVal)+'"></div>';
html+='<div class="form-group"><label>'+l.tlsLabel+'</label><input type="text" id="opt_tls_cert" placeholder="'+escAttr(certDir)+'cert.pem" value="'+escAttr(tlsCertVal)+'"></div>';
html+='<div class="form-group"><label>'+l.tlsKeyLabel+'</label><input type="text" id="opt_tls_key" placeholder="'+escAttr(certDir)+'key.pem" value="'+escAttr(tlsKeyVal)+'"></div>';
html+='<div style="font-size:12px;color:#999;margin:-8px 0 14px 0">'+l.tlsNote+'</div>';
html+='<div class="form-group"><label><input type="checkbox" id="opt_open_new_files"'+(openNewFiles==='true'?' checked':'')+'> '+l.openNewFilesLabel+'</label></div>';
html+='<div class="form-group"><label>'+l.designLabel+'</label><select id="opt_design"><option value="default"'+(curDesign==='default'?' selected':'')+'>'+l.designDefault+'</option><option value="light"'+(curDesign==='light'?' selected':'')+'>'+l.designLight+'</option></select></div>';
html+='<div class="form-group"><label>My Name</label><input type="text" id="opt_my_name" placeholder="My Name" value="'+escAttr(localStorage.getItem('ht_my_name')||'')+'"></div>';
html+='<div class="form-group"><label>'+l.smartphonePrefixLabel+'</label><input type="text" id="opt_smartphone_prefix" placeholder="MYSMARTPHONE" value="'+escAttr(smartphonePrefixVal)+'"></div>';
html+='<div style="font-size:12px;color:#999;margin:-8px 0 14px 0">'+l.smartphonePrefixNote+'</div>';
html+='<div class="form-group"><label>'+l.imagesPathLabel+'</label><input type="text" id="opt_images_path" placeholder="/images" value="'+escAttr(imagesPathVal)+'"></div>';
html+='<div style="font-size:12px;color:#999;margin:-8px 0 14px 0">'+l.imagesPathNote+'</div>';
html+='<button class="btn" id="opt_apply">'+l.apply+'</button>';
html+='<button class="btn" id="opt_import" style="margin-left:8px;background:#00695c">'+l.importViewer+'</button>';
html+='<div id="opt_status"></div>';
html+='<div class="back"><a href="#" onclick="event.preventDefault();window.top.location.href=window.location.origin+\'/editor.html\'">'+l.back+'</a></div>';
document.body.innerHTML=html;

document.getElementById('opt_apply').onclick=function(){
	var nl=document.getElementById('opt_lang').value;
	var np=document.getElementById('opt_port').value;
	var tc=document.getElementById('opt_tls_cert').value;
	var tk=document.getElementById('opt_tls_key').value;
	var s=document.getElementById('opt_status');
	s.className='';s.textContent='...';
	var h={'Content-Type':'application/x-www-form-urlencoded'};
	if(token)h['X-HT-Token']=token;
	var nof=document.getElementById('opt_open_new_files').checked?'true':'false';
	var nd=document.getElementById('opt_design').value;
	var nm=document.getElementById('opt_my_name').value;
	var sp=document.getElementById('opt_smartphone_prefix').value;
	var ip=document.getElementById('opt_images_path').value;
	localStorage.setItem('ht_my_name',nm);
	fetch('/api/editor/options',{method:'POST',headers:h,body:'lang='+encodeURIComponent(nl)+'&port='+encodeURIComponent(np)+'&tls_cert='+encodeURIComponent(tc)+'&tls_key='+encodeURIComponent(tk)+'&open_new_files='+encodeURIComponent(nof)+'&design='+encodeURIComponent(nd)+'&my_name='+encodeURIComponent(nm)+'&smartphone_prefix='+encodeURIComponent(sp)+'&images_path='+encodeURIComponent(ip)}).then(function(r){
		if(r.ok){
			if(window.parent&&window.parent.htApplyDesign)window.parent.htApplyDesign(nd);
			if(window.parent&&window.parent.__ht_editor_opts){window.parent.__ht_editor_opts.lang=nl;window.parent.__ht_editor_opts.open_new_files=(nof==='true');window.parent.__ht_editor_opts.smartphone_prefix=sp;window.parent.__ht_editor_opts.images_path=ip;}
			if(window.parent&&window.parent.setLang){window.parent.setLang(nl);var _pSel=window.parent.document&&window.parent.document.getElementById('langSelect');if(_pSel){_pSel.value=nl}}
		}
		if(!r.ok)throw new Error(r.status);
		s.className='status';s.textContent=l.saved;
	}).catch(function(e){
		s.className='status error';s.textContent=l.err+e.message;
	});
};
document.getElementById('opt_import').onclick=function(){
	var s=document.getElementById('opt_status');
	s.className='';s.textContent='...';
	fetch('/api/editor/options/import-viewer').then(function(r){return r.json()}).then(function(d){
		if(d.lang){document.getElementById('opt_lang').value=d.lang}
		if(d.port){document.getElementById('opt_port').value=d.port}
		s.className='status';s.textContent=l.imported;
	}).catch(function(e){
		s.className='status error';s.textContent=l.err+e.message;
	});
};
</script>
</body></html>`, tokenJSVal, langJS, portJS, tlsCertJS, tlsKeyJS, certDirJS, openNewFilesJS, designJS, smartphonePrefixJS, imagesPathJS)
}

func init() {
	fileLocks = make(map[string]string)
}

func initProjectFiles() {
	projectFiles = make(map[string]bool)
	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == ".svn" || name == "node_modules" || name == "build" || name == "target" || name == ".cache" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(rootDir, path)
		if err != nil {
			return nil
		}
		projectFiles["/"+filepath.ToSlash(rel)] = true
		return nil
	})
	if err != nil {
		log.Printf("Warning: cannot scan %s: %v", rootDir, err)
	}
}

func isAllowedProjectFile(name string) bool {
	clean := path.Clean(name)
	if projectFiles[clean] {
		return true
	}
	if clean == "/" || clean == "." {
		return true
	}
	if clean == "index.html" && projectFiles["/index.html"] {
		return true
	}
	return false
}

type projectFS struct{}

func (projectFS) Open(name string) (http.File, error) {
	if !isAllowedProjectFile(name) {
		return nil, os.ErrNotExist
	}
	return http.Dir(rootDir).Open(name)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		// Strip CR/LF so a crafted path cannot forge log lines.
		method := strings.ReplaceAll(strings.ReplaceAll(r.Method, "\n", ""), "\r", "")
		p := strings.ReplaceAll(strings.ReplaceAll(r.URL.Path, "\n", ""), "\r", "")
		accessLog.Printf("%s %s %d", method, p, sw.status)
	})
}

func main() {
	hideConsole()

	port := flag.Int("port", 0, "HTTP port (0 = random available)")
	listen := flag.Int("listen", -1, "Static port")
	dir := flag.String("dir", "www", "Content directory to serve (for viewing)")
	root := flag.String("root", "", "Project root for editing (default: parent of content dir)")
	lang := flag.String("lang", "", "Initial language (en-US, pt-BR, es-ES)")
	logFile := flag.String("log", "", "Access log file")
	tlsCert := flag.String("tls-cert", "", "TLS certificate file (enables HTTPS)")
	tlsKey := flag.String("tls-key", "", "TLS key file (enables HTTPS)")
	flag.Parse()

	contentDir = *dir
	rootDir = *root
	if rootDir == "" {
		absContent, _ := filepath.Abs(contentDir)
		rootDir = filepath.Dir(absContent)
	}
	if absRoot, err := filepath.Abs(rootDir); err == nil {
		// An explicitly configured root may itself be a symlink. Resolve it
		// here so the project scan walks the real directory instead of
		// skipping the symlink root and serving an empty page. Symlinks
		// below the root are still rejected by ensureNoSymlink.
		if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
			rootDir = resolved
		} else {
			rootDir = absRoot
		}
	}
	tlsCertFile = *tlsCert
	tlsKeyFile = *tlsKey
	if (tlsCertFile != "") != (tlsKeyFile != "") {
		log.Fatalf("Both -tls-cert and -tls-key must be specified together")
	}
	useTLS = tlsCertFile != "" && tlsKeyFile != ""
	initDataDir()
	initProjectFiles()
	optionsMu.Lock()
	savedOptions = readEditorOptions()
	optionsMu.Unlock()
	// Apply saved TLS options if not overridden by CLI
	if tlsCertFile == "" && savedOptions.TLSCert != "" {
		tlsCertFile = savedOptions.TLSCert
	}
	if tlsKeyFile == "" && savedOptions.TLSKey != "" {
		tlsKeyFile = savedOptions.TLSKey
	}
	useTLS = tlsCertFile != "" && tlsKeyFile != ""

	if *lang == "" && savedOptions.Lang != "" {
		*lang = savedOptions.Lang
	}
	if *lang != "" && !validEditorLangs[*lang] {
		*lang = ""
	}

	if *logFile != "" {
		f, err := os.Create(*logFile)
		if err != nil {
			log.Fatalf("Cannot open log file: %v", err)
		}
		accessLog = log.New(f, "", log.LstdFlags)
	} else {
		accessLog = log.New(io.Discard, "", log.LstdFlags)
	}

	rotateToken()

	if *listen == -1 && savedOptions.Port != "" && *port == 0 {
		if p, err := strconv.Atoi(strings.TrimSpace(savedOptions.Port)); err == nil && p >= 1 && p <= 65535 {
			*port = p
		}
	}

	addr := resolveAddr(*port, *listen)
	pageURL = buildPageURL(addr, *lang)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/editor/tree", editorTreeHandler)
	mux.HandleFunc("/api/editor/read", editorReadHandler)
	mux.HandleFunc("/api/editor/file-stat", fileStatHandler)
	mux.HandleFunc("/api/editor/save", editorSaveHandler)
	mux.HandleFunc("/api/editor/unlock", editorUnlockHandler)
	mux.HandleFunc("/api/editor/create-class", createClassHandler)
	mux.HandleFunc("/api/editor/create-family", createFamilyHandler)
	mux.HandleFunc("/api/editor/create-smartphone", createSmartphoneHandler)
	mux.HandleFunc("/api/editor/git-status", gitStatusHandler)
	mux.HandleFunc("/api/editor/session", sessionHandler)
	mux.HandleFunc("/api/editor/related-files", relatedFilesHandler)
	mux.HandleFunc("/api/editor/source-file", sourceFileHandler)
	mux.HandleFunc("/api/editor/file-indexes", fileIndexesHandler)
	mux.HandleFunc("/api/editor/lang-index-files", langIndexFilesHandler)
	mux.HandleFunc("/api/editor/find-source", findSourceHandler)
	mux.HandleFunc("/api/editor/link-source", linkSourceHandler)
	mux.HandleFunc("/api/editor/source-formats", sourceFormatsHandler)
	mux.HandleFunc("/api/editor/images", imagesHandler)
	mux.HandleFunc("/api/editor/image", imageFileHandler)
	mux.HandleFunc("/api/editor/create-source", createSourceHandler)
	mux.HandleFunc("/api/editor/history", historyHandler)
	mux.HandleFunc("/api/editor/options", optionsHandler)
	mux.HandleFunc("/api/editor/options/page", optionsPageHandler)
	mux.HandleFunc("/api/editor/options/import-viewer", importViewerOptionsHandler)
	mux.HandleFunc("/api/version", versionHandler)
	mux.HandleFunc("/api/editor/version", versionHandler)
	mux.HandleFunc("/api/open/external", openExternalHandler)
	mux.HandleFunc("/api/dev/log", devLogHandler)
	mux.HandleFunc("/api/dev/page", devPageHandler)
	mux.HandleFunc("/metrics", metricsHandler)
	mux.HandleFunc("/api/editor/viewer", viewHandler)
	cacheFS := http.FileServer(http.Dir(getCacheDir()))
	mux.Handle("/.ht_src_cache/", http.StripPrefix("/.ht_src_cache/", cacheFS))
	fs := http.FileServer(projectFS{})
	mux.Handle("/", logMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/editor.html", http.StatusFound)
			return
		}
		fs.ServeHTTP(w, r)
	})))

	srv = &http.Server{Addr: addr, Handler: metricsMiddleware(originGuard(mux))}

	go func() {
		var err error
		if tlsCertFile != "" && tlsKeyFile != "" {
			err = srv.ListenAndServeTLS(tlsCertFile, tlsKeyFile)
		} else {
			err = srv.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	fmt.Printf("HistoryTracers Editor  %s\n", pageURL)

	runWindow()

	srv.Close()
	fmt.Println("Stopped.")
}

func htBuildSourceFileFromDB(uuid string) ([]byte, error) {
	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("database not found: %s", dbPath)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM files WHERE fil_id = ?", uuid).Scan(&count)
	if err != nil || count == 0 {
		return nil, fmt.Errorf("source file %s not found in database", uuid)
	}

	rows, err := db.Query(`
		SELECT c.cit_type, s.src_id, COALESCE(s.sfo_id, ''), s.src_citation, s.src_date, s.src_publish_date, COALESCE(s.src_url, '')
		FROM citation c
		JOIN sources s ON c.src_id = s.src_id
		WHERE c.fil_id = ?
	`, uuid)
	if err != nil {
		return nil, fmt.Errorf("failed to query sources: %w", err)
	}
	defer rows.Close()

	sf := common.HTSourceFile{
		License:    []string{"SPDX-License-Identifier: GPL-3.0-or-later", "CC BY-NC 4.0 DEED"},
		LastUpdate: []string{""},
		Version:    1,
		Type:       "sources",
	}

	for rows.Next() {
		var citType int
		var elem common.HTSourceElement
		if err := rows.Scan(&citType, &elem.ID, &elem.SfoID, &elem.Citation, &elem.Date, &elem.PublishDate, &elem.URL); err != nil {
			continue
		}
		switch citType {
		case 0:
			sf.PrimarySources = append(sf.PrimarySources, elem)
		case 1:
			sf.ReferencesSources = append(sf.ReferencesSources, elem)
		case 2:
			sf.ReligiousSources = append(sf.ReligiousSources, elem)
		case 3:
			sf.SocialMediaSources = append(sf.SocialMediaSources, elem)
		}
	}

	data, err := json.MarshalIndent(sf, "", "   ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal source file: %w", err)
	}

	return data, nil
}

func htGenerateSourceTempFile(uuid string) (string, error) {
	data, err := htBuildSourceFileFromDB(uuid)
	if err != nil {
		return "", err
	}

	if err := ensureCacheDirPath(); err != nil {
		return "", err
	}
	cacheDir := getCacheDir()
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		return "", fmt.Errorf("failed to create cache directory: %w", err)
	}

	dst := filepath.Join(cacheDir, uuid+".json")
	if err := ensureNoSymlink(cacheDir, dst); err != nil {
		return "", err
	}
	if err := os.WriteFile(dst, data, 0600); err != nil {
		return "", fmt.Errorf("failed to write source file: %w", err)
	}

	return filepath.Join(".ht_src_cache", uuid+".json"), nil
}

func htSaveSourceFileToDB(uuid string, data []byte) error {
	var sf common.HTSourceFile
	if err := json.Unmarshal(data, &sf); err != nil {
		return fmt.Errorf("invalid source file JSON: %w", err)
	}

	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return fmt.Errorf("database not found: %s", dbPath)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	if err := htMigrateSourceURLs(db); err != nil {
		log.Printf("WARNING migrate sources: %v", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	fileStmt, err := tx.Prepare(`INSERT OR IGNORE INTO files (fil_id, fil_desc) VALUES (?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare file statement: %w", err)
	}
	defer fileStmt.Close()

	// Upsert on src_id only: INSERT OR REPLACE would also delete any other
	// source row whose src_url collides on the unique index, losing data.
	srcStmt, err := tx.Prepare(`INSERT INTO sources (src_id, sfo_id, src_citation, src_date, src_publish_date, src_url) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(src_id) DO UPDATE SET sfo_id = excluded.sfo_id, src_citation = excluded.src_citation, src_date = excluded.src_date, src_publish_date = excluded.src_publish_date, src_url = excluded.src_url`)
	if err != nil {
		return fmt.Errorf("failed to prepare source statement: %w", err)
	}
	defer srcStmt.Close()

	citStmt, err := tx.Prepare(`INSERT OR IGNORE INTO citation (fil_id, src_id, cit_type) VALUES (?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare citation statement: %w", err)
	}
	defer citStmt.Close()

	if _, err := tx.Exec("DELETE FROM citation WHERE fil_id = ?", uuid); err != nil {
		return fmt.Errorf("failed to delete citations: %w", err)
	}

	apaUUID := "a1b2c3d4-0000-4000-8000-000000000001"

	insertSources := func(elems []common.HTSourceElement, citType int) error {
		for _, elem := range elems {
			if strings.TrimSpace(elem.ID) == "" {
				return fmt.Errorf("source with empty uuid (citation %q)", clampLen(elem.Citation, 80))
			}
			sfoID := elem.SfoID
			if sfoID == "" {
				sfoID = apaUUID
			}
			trimmedURL := strings.TrimSpace(elem.URL)
			if _, err := srcStmt.Exec(elem.ID, sfoID, elem.Citation, elem.Date, elem.PublishDate, trimmedURL); err != nil {
				if isUniqueConstraintError(err) {
					return fmt.Errorf("source %s: src_url %q already used by another source", elem.ID, trimmedURL)
				}
				return fmt.Errorf("source %s: %w", elem.ID, err)
			}
			if _, err := citStmt.Exec(uuid, elem.ID, citType); err != nil {
				return fmt.Errorf("citation %s: %w", elem.ID, err)
			}
		}
		return nil
	}

	for citType, elems := range [][]common.HTSourceElement{sf.PrimarySources, sf.ReferencesSources, sf.ReligiousSources, sf.SocialMediaSources} {
		if err := insertSources(elems, citType); err != nil {
			return err
		}
	}

	if _, err := fileStmt.Exec(uuid, ""); err != nil {
		return fmt.Errorf("failed to insert file entry: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func relatedFilesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	uuidStr := r.URL.Query().Get("uuid")
	if uuidStr == "" {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	if _, err := uuid.Parse(uuidStr); err != nil {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	result := make([]map[string]string, 0)
	langDir := filepath.Join(rootDir, "lang")
	langEntries, err := os.ReadDir(langDir)
	if err == nil {
		for _, e := range langEntries {
			if !e.IsDir() || e.Name() == "sources" {
				continue
			}
			if !strings.Contains(e.Name(), "-") {
				continue
			}
			langName := e.Name()
			langPath := filepath.Join(langDir, langName)
			// check root language directory
			candidate := filepath.Join(langPath, uuidStr+".json")
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				rel, _ := filepath.Rel(rootDir, candidate)
				result = append(result, map[string]string{
					"path":  filepath.ToSlash(rel),
					"label": langName,
				})
				continue
			}
			// check subdirectories (smGame, etc.)
			subEntries, err := os.ReadDir(langPath)
			if err == nil {
				for _, sub := range subEntries {
					if !sub.IsDir() {
						continue
					}
					candidate := filepath.Join(langPath, sub.Name(), uuidStr+".json")
					if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
						rel, _ := filepath.Rel(rootDir, candidate)
						result = append(result, map[string]string{
							"path":  filepath.ToSlash(rel),
							"label": langName,
						})
						break
					}
				}
			}
			// smartphone files live under <prefix>/src/smartphone/<lang>/
			smartCandidate := filepath.Join(smartphoneDirForLang(langName), uuidStr+".json")
			if info, err := os.Stat(smartCandidate); err == nil && !info.IsDir() {
				if rel, err := filepath.Rel(rootDir, smartCandidate); err == nil && !strings.HasPrefix(rel, "..") {
					result = append(result, map[string]string{
						"path":  filepath.ToSlash(rel),
						"label": langName,
					})
				}
			}
		}
	}
	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")
	if _, err := os.Stat(dbPath); err == nil {
		db, err := sql.Open("sqlite", dbPath)
		if err == nil {
			var count int
			if db.QueryRow("SELECT COUNT(*) FROM files WHERE fil_id = ?", uuidStr).Scan(&count) == nil && count > 0 {
				if tempPath, err := htGenerateSourceTempFile(uuidStr); err == nil {
					result = append(result, map[string]string{
						"path":  tempPath,
						"label": "Source",
					})
				}
			}
			db.Close()
		}
	}
	jsCandidate := filepath.Join(rootDir, "js", uuidStr+".js")
	if info, err := os.Stat(jsCandidate); err == nil && !info.IsDir() {
		rel, _ := filepath.Rel(rootDir, jsCandidate)
		result = append(result, map[string]string{
			"path":  filepath.ToSlash(rel),
			"label": "JavaScript",
		})
	}
	json.NewEncoder(w).Encode(result)
}

func sourceFileHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	uuidStr := r.URL.Query().Get("uuid")
	if uuidStr == "" {
		json.NewEncoder(w).Encode(map[string]string{})
		return
	}
	if _, err := uuid.Parse(uuidStr); err != nil {
		json.NewEncoder(w).Encode(map[string]string{})
		return
	}
	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")
	if _, err := os.Stat(dbPath); err != nil {
		json.NewEncoder(w).Encode(map[string]string{})
		return
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{})
		return
	}
	defer db.Close()
	var count int
	if db.QueryRow("SELECT COUNT(*) FROM files WHERE fil_id = ?", uuidStr).Scan(&count) != nil || count == 0 {
		json.NewEncoder(w).Encode(map[string]string{})
		return
	}
	tempPath, err := htGenerateSourceTempFile(uuidStr)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{
		"path":  tempPath,
		"label": "Source",
	})
}

func fileIndexesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	lang := r.URL.Query().Get("lang")
	uuidStr := r.URL.Query().Get("uuid")
	if lang == "" || uuidStr == "" {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	if !validEditorLangs[lang] {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	if _, err := uuid.Parse(uuidStr); err != nil {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	result := make([]map[string]string, 0)
	langDir := filepath.Join(rootDir, "lang", lang)
	entries, err := os.ReadDir(langDir)
	if err != nil {
		json.NewEncoder(w).Encode(result)
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".json")
		if _, err := uuid.Parse(name); err == nil {
			continue
		}
		candidate := filepath.Join(langDir, e.Name())
		data, err := os.ReadFile(candidate)
		if err != nil {
			continue
		}
		if strings.Contains(string(data), uuidStr) {
			rel, _ := filepath.Rel(rootDir, candidate)
			result = append(result, map[string]string{
				"path":  filepath.ToSlash(rel),
				"label": name,
			})
		}
	}
	json.NewEncoder(w).Encode(result)
}

func langIndexFilesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	name := r.URL.Query().Get("name")
	if name == "" {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	cleanName := path.Clean(name)
	if strings.Contains(cleanName, "..") || strings.Contains(cleanName, "/") || strings.Contains(cleanName, "\\") || path.IsAbs(cleanName) || len(cleanName) > 128 {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	result := make([]map[string]string, 0)
	langDir := filepath.Join(rootDir, "lang")
	entries, err := os.ReadDir(langDir)
	if err != nil {
		json.NewEncoder(w).Encode(result)
		return
	}
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "sources" || !strings.Contains(e.Name(), "-") {
			continue
		}
		candidate := filepath.Join(langDir, e.Name(), name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			rel, _ := filepath.Rel(rootDir, candidate)
			result = append(result, map[string]string{
				"path":  filepath.ToSlash(rel),
				"label": e.Name(),
			})
		}
	}
	json.NewEncoder(w).Encode(result)
}

func findSourceHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	q := r.URL.Query().Get("q")
	if q == "" {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	defer db.Close()
	var rows *sql.Rows
	likeQ := "%" + q + "%"
	// Bound the result set: this backs a type-as-you-search UI and a
	// full-table dump would freeze both server and browser.
	const findSourceLimit = 200
	if _, err := uuid.Parse(q); err == nil {
		rows, err = db.Query("SELECT s.src_id, s.src_citation, s.src_url, s.src_date, s.src_publish_date FROM sources s WHERE s.src_id LIKE ? OR s.src_url LIKE ? ORDER BY s.src_id LIMIT ?", likeQ, likeQ, findSourceLimit)
	} else {
		rows, err = db.Query("SELECT s.src_id, s.src_citation, s.src_url, s.src_date, s.src_publish_date FROM sources s WHERE s.src_citation LIKE ? OR s.src_url LIKE ? ORDER BY s.src_id LIMIT ?", likeQ, likeQ, findSourceLimit)
	}
	if err != nil {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	defer rows.Close()
	result := make([]map[string]string, 0)
	for rows.Next() {
		var srcID, srcCitation, srcURL, srcDate, srcPublishDate string
		if err := rows.Scan(&srcID, &srcCitation, &srcURL, &srcDate, &srcPublishDate); err != nil {
			continue
		}
		ct := lookupCitTypeDB(db, srcID)
		result = append(result, map[string]string{
			"src_id":           srcID,
			"src_citation":     srcCitation,
			"src_url":          srcURL,
			"src_date":         srcDate,
			"src_publish_date": srcPublishDate,
			"cit_type":         strconv.Itoa(ct),
		})
	}
	json.NewEncoder(w).Encode(result)
}

func lookupCitType(srcID string) int {
	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return 0
	}
	defer db.Close()
	return lookupCitTypeDB(db, srcID)
}

// lookupCitTypeDB returns the citation type used for srcID when it is
// unambiguous (a single distinct type), otherwise 0.
func lookupCitTypeDB(db *sql.DB, srcID string) int {
	var types []int
	rows, err := db.Query(`SELECT DISTINCT cit_type FROM citation WHERE src_id = ?`, srcID)
	if err != nil {
		return 0
	}
	defer rows.Close()

	for rows.Next() {
		var t int
		if err := rows.Scan(&t); err == nil {
			types = append(types, t)
		}
	}

	if len(types) == 1 {
		return types[0]
	}
	return 0
}

func linkSourceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fileUUID := r.FormValue("file_uuid")
	srcID := r.FormValue("src_id")
	srcCitation := r.FormValue("src_citation")
	srcDate := r.FormValue("src_date")
	srcPublishDate := r.FormValue("src_publish_date")
	srcURL := strings.TrimSpace(r.FormValue("src_url"))
	citTypeStr := r.FormValue("cit_type")

	if fileUUID == "" || srcID == "" {
		json.NewEncoder(w).Encode(map[string]string{"error": "file_uuid and src_id are required"})
		return
	}

	var citType int
	if citTypeStr != "" {
		citType = 0
		if v, err := strconv.Atoi(citTypeStr); err == nil {
			citType = v
		}
		if citType < 0 || citType > 3 {
			citType = 0
		}
	} else {
		citType = lookupCitType(srcID)
	}

	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		json.NewEncoder(w).Encode(map[string]string{"error": "database not found"})
		return
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to open database"})
		return
	}
	defer db.Close()

	if err := htMigrateSourceURLs(db); err != nil {
		log.Printf("WARNING migrate sources: %v", err)
	}

	tx, err := db.Begin()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to begin transaction"})
		return
	}
	defer tx.Rollback()

	fileStmt, err := tx.Prepare(`INSERT OR IGNORE INTO files (fil_id, fil_desc) VALUES (?, ?)`)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to prepare file statement"})
		return
	}
	defer fileStmt.Close()

	// Linking only adds a missing source row; an existing one keeps its
	// sfo_id and fields (the client does not send sfo_id, and INSERT OR
	// REPLACE also deleted rows colliding on the unique src_url index).
	srcStmt, err := tx.Prepare(`INSERT INTO sources (src_id, sfo_id, src_citation, src_date, src_publish_date, src_url) VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(src_id) DO NOTHING`)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to prepare source statement"})
		return
	}
	defer srcStmt.Close()

	citStmt, err := tx.Prepare(`INSERT OR IGNORE INTO citation (fil_id, src_id, cit_type) VALUES (?, ?, ?)`)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to prepare citation statement"})
		return
	}
	defer citStmt.Close()

	apaUUID := "a1b2c3d4-0000-4000-8000-000000000001"

	if _, err := fileStmt.Exec(fileUUID, ""); err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to insert file"})
		return
	}
	if _, err := srcStmt.Exec(srcID, apaUUID, srcCitation, srcDate, srcPublishDate, srcURL); err != nil {
		if isUniqueConstraintError(err) {
			json.NewEncoder(w).Encode(map[string]string{"error": "src_url already exists"})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to insert source"})
		return
	}
	if _, err := citStmt.Exec(fileUUID, srcID, citType); err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to link source to file"})
		return
	}

	if err := tx.Commit(); err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to commit transaction"})
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// sourceFormatsHandler returns the available source formats from the
// source_format table so the editor can build the "sfo_id" selector.
func sourceFormatsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT sfo_id, sfo_name FROM source_format ORDER BY sfo_name")
	if err != nil {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}
	defer rows.Close()

	result := make([]map[string]string, 0)
	for rows.Next() {
		var sfoID, sfoName string
		if err := rows.Scan(&sfoID, &sfoName); err != nil {
			continue
		}
		result = append(result, map[string]string{"sfo_id": sfoID, "sfo_name": sfoName})
	}
	json.NewEncoder(w).Encode(result)
}

func imagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	dirParam := r.URL.Query().Get("dir")
	imagesRoot := getImagesRoot()
	if dirParam == "" {
		entries, err := os.ReadDir(imagesRoot)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"dirs": []string{}})
			return
		}
		dirs := []string{}
		for _, e := range entries {
			if !e.IsDir() || isSymlink(e) {
				continue
			}
			name := e.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			dirs = append(dirs, name)
		}
		sort.Slice(dirs, func(i, j int) bool {
			return strings.ToLower(dirs[i]) < strings.ToLower(dirs[j])
		})
		json.NewEncoder(w).Encode(map[string]interface{}{"dirs": dirs})
		return
	}
	clean := path.Clean(dirParam)
	if strings.Contains(clean, "..") || strings.Contains(clean, "/") || strings.Contains(clean, "\\") {
		http.Error(w, "invalid dir", http.StatusBadRequest)
		return
	}
	target := filepath.Join(imagesRoot, clean)
	if err := ensureNoSymlink(imagesRoot, target); err != nil {
		http.Error(w, "invalid dir", http.StatusBadRequest)
		return
	}
	info, err := os.Lstat(target)
	if err != nil || !info.IsDir() {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"files": []string{}})
		return
	}
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".svg": true, ".bmp": true, ".avif": true}
	files := []string{}
	for _, e := range entries {
		if e.IsDir() || isSymlink(e) {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		ext := strings.ToLower(path.Ext(name))
		if !allowed[ext] {
			continue
		}
		files = append(files, name)
	}
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i]) < strings.ToLower(files[j])
	})
	json.NewEncoder(w).Encode(map[string]interface{}{"dir": clean, "files": files})
}

func imageFileHandler(w http.ResponseWriter, r *http.Request) {
	dirParam := r.URL.Query().Get("dir")
	fileParam := r.URL.Query().Get("file")
	if dirParam == "" || fileParam == "" {
		// also support ?path=images/dir/file
		if p := r.URL.Query().Get("path"); p != "" {
			clean := path.Clean(p)
			if strings.Contains(clean, "..") {
				http.Error(w, "invalid path", http.StatusBadRequest)
				return
			}
			// remove leading images/ or /images/ prefix if present
			trimmed := strings.TrimPrefix(clean, "images/")
			trimmed = strings.TrimPrefix(trimmed, "/images/")
			trimmed = strings.TrimPrefix(trimmed, "/")
			parts := strings.SplitN(trimmed, "/", 2)
			if len(parts) == 2 {
				dirParam = parts[0]
				fileParam = parts[1]
			} else {
				http.Error(w, "invalid path", http.StatusBadRequest)
				return
			}
		} else {
			http.Error(w, "missing dir/file", http.StatusBadRequest)
			return
		}
	}
	cleanDir := path.Clean(dirParam)
	cleanFile := path.Clean(fileParam)
	if strings.Contains(cleanDir, "..") || strings.Contains(cleanDir, "/") || strings.Contains(cleanDir, "\\") {
		http.Error(w, "invalid dir", http.StatusBadRequest)
		return
	}
	if strings.Contains(cleanFile, "..") || strings.Contains(cleanFile, "/") || strings.Contains(cleanFile, "\\") {
		http.Error(w, "invalid file", http.StatusBadRequest)
		return
	}
	imagesRoot := getImagesRoot()
	target := filepath.Join(imagesRoot, cleanDir, cleanFile)
	if err := ensureNoSymlink(imagesRoot, target); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	info, err := os.Lstat(target)
	if err != nil || info.IsDir() {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	ext := strings.ToLower(path.Ext(cleanFile))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".svg": true, ".bmp": true, ".avif": true}
	if !allowed[ext] {
		http.Error(w, "not allowed", http.StatusForbidden)
		return
	}
	http.ServeFile(w, r, target)
}

// dateRE matches the YYYY-MM-DD date format used by the sources table.
// yearRE matches the YYYY format also accepted for sources.
var dateRE = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
var yearRE = regexp.MustCompile(`^[0-9]{4}$`)

// validSourceDate reports whether the given date is empty or uses the
// YYYY-MM-DD or YYYY format expected by the sources table.
func validSourceDate(value string) bool {
	if value == "" {
		return true
	}
	if yearRE.MatchString(value) {
		return true
	}
	if !dateRE.MatchString(value) {
		return false
	}
	// Validate month/day when full date is provided.
	parts := strings.Split(value, "-")
	if len(parts) != 3 {
		return false
	}
	y, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	d, _ := strconv.Atoi(parts[2])
	if m < 1 || m > 12 {
		return false
	}
	dim := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	if (y%4 == 0 && y%100 != 0) || y%400 == 0 {
		dim[1] = 29
	}
	return d >= 1 && d <= dim[m-1]
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") || strings.Contains(msg, "unique constraint")
}

func htMigrateSourceURLs(db *sql.DB) error {
	if _, err := db.Exec(`UPDATE sources SET src_url = TRIM(src_url) WHERE src_url != TRIM(src_url)`); err != nil {
		if !strings.Contains(err.Error(), "no such table") {
			return fmt.Errorf("trim src_url: %w", err)
		}
	}
	// Audit: capture all UUIDs with duplicated src_url before dedup so callers
	// can reconcile HTSource objects in lang/* JSON files that reference the
	// discarded IDs. Keep IF NOT EXISTS to preserve pre-dedup audit on later runs.
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS temp_sources (src_id TEXT PRIMARY KEY, src_url TEXT NOT NULL, normalized_url TEXT NOT NULL)`); err != nil {
		return fmt.Errorf("create temp_sources table: %w", err)
	}
	var cnt int
	if err := db.QueryRow(`SELECT COUNT(*) FROM temp_sources`).Scan(&cnt); err == nil && cnt == 0 {
		if _, err := db.Exec(`INSERT INTO temp_sources (src_id, src_url, normalized_url) SELECT s.src_id, s.src_url, TRIM(s.src_url) FROM sources s WHERE TRIM(s.src_url) != '' AND TRIM(s.src_url) IN (SELECT TRIM(src_url) FROM sources WHERE TRIM(src_url) != '' GROUP BY TRIM(src_url) HAVING COUNT(*) > 1)`); err != nil {
			if !strings.Contains(err.Error(), "no such table") {
				return fmt.Errorf("populate temp_sources: %w", err)
			}
		}
	}
	// Select best source per duplicated URL (most info in sources table) and
	// store in temp_keep_source. This will be used as the keeper during dedup
	// instead of arbitrary lexicographic order. Keep IF NOT EXISTS to preserve
	// pre-dedup audit on subsequent runs.
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS temp_keep_source (normalized_url TEXT PRIMARY KEY, keep_src_id TEXT NOT NULL)`); err != nil {
		return fmt.Errorf("create temp_keep_source: %w", err)
	}
	var cntKeep int
	if err := db.QueryRow(`SELECT COUNT(*) FROM temp_keep_source`).Scan(&cntKeep); err == nil && cntKeep == 0 {
		if _, err := db.Exec(`INSERT INTO temp_keep_source (normalized_url, keep_src_id)
			SELECT normalized_url, src_id FROM (
				SELECT TRIM(s.src_url) AS normalized_url, s.src_id,
					ROW_NUMBER() OVER (PARTITION BY TRIM(s.src_url) ORDER BY
						(CASE WHEN s.src_citation != '' THEN 1 ELSE 0 END +
						 CASE WHEN s.src_date != '' THEN 1 ELSE 0 END +
						 CASE WHEN s.src_publish_date != '' THEN 1 ELSE 0 END +
						 CASE WHEN s.sfo_id != '' THEN 1 ELSE 0 END) DESC,
						length(s.src_citation) DESC,
						length(s.src_url) DESC,
						s.src_id ASC) AS rn
				FROM sources s
				WHERE TRIM(s.src_url) != '' AND TRIM(s.src_url) IN (
					SELECT TRIM(src_url) FROM sources WHERE TRIM(src_url) != '' GROUP BY TRIM(src_url) HAVING COUNT(*) > 1
				)
			) WHERE rn=1`); err != nil {
			return fmt.Errorf("populate temp_keep_source: %w", err)
		}
	}
	rows, err := db.Query(`SELECT tks.normalized_url, tks.keep_src_id, GROUP_CONCAT(ts.src_id) as ids
		FROM temp_keep_source tks
		JOIN temp_sources ts ON ts.normalized_url = tks.normalized_url
		GROUP BY tks.normalized_url, tks.keep_src_id`)
	if err != nil {
		if strings.Contains(err.Error(), "no such table") {
			return nil
		}
		return fmt.Errorf("query duplicates: %w", err)
	}
	defer rows.Close()
	type dupGroup struct {
		norm string
		keep string
		ids  string
	}
	var groups []dupGroup
	for rows.Next() {
		var g dupGroup
		if err := rows.Scan(&g.norm, &g.keep, &g.ids); err != nil {
			continue
		}
		groups = append(groups, g)
	}
	rows.Close()
	for _, g := range groups {
		ids := strings.Split(g.ids, ",")
		keep := g.keep
		for _, dup := range ids {
			if dup == keep {
				continue
			}
			// Only overwrite the duplicate UUID with the keeper UUID; do not
			// remove any citation or source row. The keeper UUID overwrites the
			// discarded one in referencing data, preserving citation count.
			// No DELETE is performed here per requirement to keep all citations.
			log.Printf("[OVERWRITE] duplicate src_url %q: would overwrite %s with %s (most info) – no rows deleted", g.norm, dup, keep)
		}
	}
	if _, err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_sources_src_url_unique ON sources(src_url) WHERE src_url != ''`); err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") || strings.Contains(err.Error(), "already exists") {
			log.Printf("WARNING: cannot create unique index on src_url – duplicate URLs remain (%v). Skipping index creation.", err)
			return nil
		}
		return fmt.Errorf("create unique index: %w", err)
	}
	return nil
}

// createSourceHandler inserts a new row into the sources table and links it to
// the current file in the citation table. The src_id is generated here (UUID);
// all other fields come from the editor form.
func createSourceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fileUUID := r.FormValue("file_uuid")
	sfoID := r.FormValue("sfo_id")
	srcCitation := strings.TrimSpace(r.FormValue("src_citation"))
	srcDate := r.FormValue("src_date")
	srcPublishDate := r.FormValue("src_publish_date")
	srcURL := r.FormValue("src_url")
	citTypeStr := r.FormValue("cit_type")

	if srcCitation == "" {
		json.NewEncoder(w).Encode(map[string]string{"error": "src_citation is required"})
		return
	}

	if !validSourceDate(srcDate) {
		json.NewEncoder(w).Encode(map[string]string{"error": "src_date must use the YYYY-MM-DD or YYYY format"})
		return
	}

	if !validSourceDate(srcPublishDate) {
		json.NewEncoder(w).Encode(map[string]string{"error": "src_publish_date must use the YYYY-MM-DD or YYYY format"})
		return
	}

	// Default to the APA format when none was selected.
	if sfoID == "" {
		sfoID = "a1b2c3d4-0000-4000-8000-000000000001"
	}

	citType := 0
	if citTypeStr != "" {
		v, err := strconv.Atoi(citTypeStr)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": "cit_type must be an integer"})
			return
		}
		if v < 0 || v > 3 {
			json.NewEncoder(w).Encode(map[string]string{"error": "cit_type must be between 0 and 3"})
			return
		}
		citType = v
	}

	srcURL = strings.TrimSpace(srcURL)

	dbPath := filepath.Join(rootDir, "lang", "sources", "history_tracers.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		json.NewEncoder(w).Encode(map[string]string{"error": "database not found"})
		return
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to open database"})
		return
	}
	defer db.Close()

	if err := htMigrateSourceURLs(db); err != nil {
		log.Printf("WARNING migrate sources: %v", err)
	}

	if srcURL != "" {
		var existingID string
		err := db.QueryRow(`SELECT src_id FROM sources WHERE src_url = ? LIMIT 1`, srcURL).Scan(&existingID)
		if err == nil {
			json.NewEncoder(w).Encode(map[string]string{"error": "src_url already exists", "src_id": existingID})
			return
		} else if err != sql.ErrNoRows {
			json.NewEncoder(w).Encode(map[string]string{"error": "failed to check duplicate src_url"})
			return
		}
	}

	tx, err := db.Begin()
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to begin transaction"})
		return
	}
	defer tx.Rollback()

	srcID := uuid.New().String()
	_, err = tx.Exec(`INSERT INTO sources (src_id, sfo_id, src_citation, src_date, src_publish_date, src_url) VALUES (?, ?, ?, ?, ?, ?)`,
		srcID, sfoID, srcCitation, srcDate, srcPublishDate, srcURL)
	if err != nil {
		if isUniqueConstraintError(err) && srcURL != "" {
			var existingID string
			_ = db.QueryRow(`SELECT src_id FROM sources WHERE src_url = ? LIMIT 1`, srcURL).Scan(&existingID)
			json.NewEncoder(w).Encode(map[string]string{"error": "src_url already exists", "src_id": existingID})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to insert source"})
		return
	}

	if fileUUID != "" {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO files (fil_id, fil_desc) VALUES (?, ?)`, fileUUID, ""); err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": "failed to insert file"})
			return
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO citation (fil_id, src_id, cit_type) VALUES (?, ?, ?)`,
			fileUUID, srcID, citType); err != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": "failed to link source to file"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to commit transaction"})
		return
	}

	rotateToken()
	w.Header().Set("X-HT-Next-Token", currentToken())
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "src_id": srcID})
}

func viewHandler(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(projectRoot(), "www", "index.html")
	if err := ensureNoSymlink(projectRoot(), path); err != nil {
		http.Error(w, "Viewer not available", http.StatusNotFound)
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, "Viewer not available", http.StatusNotFound)
		return
	}
	s := string(data)
	s = strings.Replace(s, `<base href="./">`, `<base href="/">`, 1)
	s = strings.Replace(s, `<base href=./>`, `<base href="/">`, 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(s))
}

func buildPageURL(addr, lang string) string {
	scheme := "http"
	if useTLS {
		scheme = "https"
	}
	u := fmt.Sprintf("%s://%s/editor.html", scheme, addr)
	if lang != "" {
		u += "?lang=" + url.QueryEscape(lang)
	}
	return u
}

func resolveAddr(port, listen int) string {
	effectivePort := port
	if listen >= 1 && listen <= 65535 {
		effectivePort = listen
	}
	if effectivePort >= 1 && effectivePort <= 65535 {
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", effectivePort))
		if err == nil {
			l.Close()
			return fmt.Sprintf("127.0.0.1:%d", effectivePort)
		}
		log.Printf("Warning: port %d unavailable (%v)", effectivePort, err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("Cannot find free port: %v", err)
	}
	addr := l.Addr().(*net.TCPAddr)
	l.Close()
	return fmt.Sprintf("127.0.0.1:%d", addr.Port)
}
