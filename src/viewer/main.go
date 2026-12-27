// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/csv"
	"encoding/gob"
	"encoding/hex"
	"encoding/json"
	"errors"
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
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

var srv *http.Server
var pageURL string
var contentDir string

// accessLog discards by default so handlers are safe before main configures
// it (for example when newMux is exercised from tests).
var accessLog = log.New(io.Discard, "", log.LstdFlags)
var tlsCertFile string
var tlsKeyFile string
var useTLS bool

var appVersion = "1.0.0"

// pdfDefaultName converts a document title into a safe default PDF file name.
func pdfDefaultName(title string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(title) {
		switch {
		case r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' ||
			r == '"' || r == '<' || r == '>' || r == '|':
			b.WriteRune('-')
		case r < 32:
			// Skip control characters.
		default:
			b.WriteRune(r)
		}
	}
	name := strings.Trim(b.String(), " .")
	if name == "" {
		name = "document"
	}
	if runes := []rune(name); len(runes) > 120 {
		name = strings.TrimSpace(string(runes[:120]))
	}
	// Keep the file name within the usual 255-byte limit, reserving four bytes
	// for the ".pdf" extension, and never cut inside a UTF-8 sequence.
	suffix := ""
	if strings.HasSuffix(strings.ToLower(name), ".pdf") {
		suffix = name[len(name)-4:]
		name = name[:len(name)-4]
	}
	if len(name) > 251 {
		name = name[:251]
		for len(name) > 0 && !utf8.ValidString(name) {
			name = name[:len(name)-1]
		}
		name = strings.TrimSpace(name)
	}
	name += suffix
	if suffix == "" {
		name += ".pdf"
	}
	return name
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"version":      appVersion,
		"releases_url": "https://github.com/historytracers/historytracers/releases",
	}); err != nil {
		log.Printf("Warning: cannot write version response: %v", err)
	}
}

type historyEntry struct {
	Page    string `json:"page"`
	ArgUUID string `json:"arg"`
	People  string `json:"people"`
	Time    int64  `json:"time"`
	Title   string `json:"title"`
	Lang    string `json:"lang"`
	Cal     string `json:"cal"`
}

var (
	historyMu     sync.Mutex
	historyFile   string
	favoritesMu   sync.Mutex
	favoritesFile string
	optionsMu     sync.Mutex
	optionsFile   string
	savedOptions  optionsData
	tokenMu       sync.RWMutex
	viewerToken   string
	uuidFile      string
	instanceUUID  []byte
)

type optionsData struct {
	Lang    string `json:"lang"`
	Cal     string `json:"cal"`
	Recreio string `json:"recreio"`
	Font    string `json:"font"`
	// MtObj is the index of the latest drawing object (see
	// htMultiplicationTableObjects in src/js/ht_math.js) chosen in a
	// times-table page. It is stored server-side, like language and
	// calendar, because browser storage does not necessarily survive a
	// viewer restart.
	MtObj string `json:"mtobj"`
	// TreeSexColors ("yes" or "no") is the option of the family tree that
	// shows men in light blue and women in light red (see
	// htEnableFamilyTreeOption in src/js/ht_common.js).
	TreeSexColors string `json:"tree_sex_colors"`
	// TreeDates ("yes" or "no") is the option of the family tree that
	// shows the known dates of the people inside their boxes.
	TreeDates string `json:"tree_dates"`
	// TreeOrder (see validTreeOrders) is the option of the family tree that
	// selects who is on the top of the couples.
	TreeOrder       string `json:"tree_order"`
	Port            string `json:"port"`
	Home            string `json:"home"`
	TLSCert         string `json:"tls_cert"`
	TLSKey          string `json:"tls_key"`
	MyName          string `json:"my_name"`
	OpenLastPage    bool   `json:"open_last_page"`
	OpenLastPageSet bool   `json:"-"`
	// MetricsDisabled hides the /metrics endpoint. It is true by default (the
	// endpoint is opt-in) and the Set flag distinguishes "chosen" from the
	// zero value of older options files.
	MetricsDisabled    bool   `json:"metrics_disabled"`
	MetricsDisabledSet bool   `json:"-"`
	LastPage           string `json:"last_page"`
}

var validLangs = map[string]bool{
	"en-US": true,
	"pt-BR": true,
	"es-ES": true,
}

var validCals = map[string]bool{
	"aymara":        true,
	"chinese":       true,
	"emesoamerican": true,
	"french":        true,
	"gregory":       true,
	"hebrew":        true,
	"hispanic":      true,
	"inca":          true,
	"islamic":       true,
	"japanese":      true,
	"javanese":      true,
	"julian":        true,
	"mapuche":       true,
	"mesoamerican":  true,
	"persian":       true,
	"shaka":         true,
}

var validRecreios = map[string]bool{
	"15": true,
	"25": true,
	"30": true,
	"35": true,
	"45": true,
	"50": true,
	"60": true,
}

var validFonts = map[string]bool{
	"small":   true,
	"default": true,
	"large":   true,
}

// validTreeOrders mirrors the values of the select htTreeOrder in
// src/js/ht_common.js.
var validTreeOrders = map[string]bool{"lineage": true, "women": true, "men": true}

// validMtObjs mirrors the size of htMultiplicationTableObjects in
// src/js/ht_math.js: one entry per drawing-object selector option.
var validMtObjs = map[string]bool{
	"0": true, "1": true, "2": true, "3": true, "4": true,
	"5": true, "6": true, "7": true, "8": true, "9": true,
	"10": true, "11": true, "12": true, "13": true, "14": true,
	"15": true, "16": true, "17": true, "18": true, "19": true,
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
// JS string literals or HTML attributes. Legitimate file paths and home
// URLs never contain them.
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

// validPersonID reports whether s is a usable person_id: a short identifier
// made of ASCII letters, digits and hyphens (person IDs are UUIDs).
func validPersonID(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

// isValidHomeOrLastPage reports whether s is a safe in-app home/last-page
// URL: an index.html path optionally followed by ?/#/& query, without
// characters that break out of HTML/JS/HTTP contexts.
func isValidHomeOrLastPage(s string) bool {
	if s == "" || len(s) > 2048 {
		return false
	}
	if strings.ContainsAny(s, "<>\"'`\\ \t\n\r\x00") {
		return false
	}
	trimmed := strings.TrimLeft(s, "/")
	if trimmed == "index.html" {
		return true
	}
	for _, prefix := range []string{"index.html?", "index.html#", "index.html&"} {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	return false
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

func checkToken(r *http.Request) bool {
	tokenMu.RLock()
	tok := viewerToken
	tokenMu.RUnlock()
	// The header token is used by JavaScript running in the webview; it is
	// only ever sent to this viewer's own origin, so an external browser
	// holding a copied /api URL stays locked.
	if tok != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-HT-Token")), []byte(tok)) == 1 {
		return true
	}
	// Document navigations (iframes, history/favorites/options pages) cannot
	// set headers, so they rely on the viewer-origin condition instead.
	return viewerOriginMatch(r)
}

// viewerOriginMatch reports whether the request was initiated by a document
// served by this viewer. Browsers attach Origin/Referer carrying the
// initiating page's scheme, host and port: the host:port must equal the one
// the request was addressed to (so a page on another loopback port fails)
// and must itself be loopback (so a remote origin that rebinds to this
// machine fails). A navigation with neither header — a typed URL in an
// external browser — is refused. Cookies cannot express this condition:
// they are scoped to the host but ignore the port, so any page on the same
// host could read and replay them.
func viewerOriginMatch(r *http.Request) bool {
	if !isLoopbackHostPort(r.Host) {
		return false
	}
	for _, header := range []string{"Origin", "Referer"} {
		value := r.Header.Get(header)
		if value == "" {
			continue
		}
		u, err := url.Parse(value)
		if err != nil || u.Host == "" {
			continue
		}
		if u.Host == r.Host {
			return true
		}
	}
	return false
}

// isLoopbackHostPort reports whether hostport (Host-header form, with an
// optional port) names the loopback interface.
func isLoopbackHostPort(hostport string) bool {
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

// currentToken returns the active token under a read lock. Use it for
// every read outside rotateToken; viewerToken itself must only be
// touched with tokenMu held (rotateToken takes the write lock).
func currentToken() string {
	tokenMu.RLock()
	defer tokenMu.RUnlock()
	return viewerToken
}

func rotateToken() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		log.Fatalf("Cannot generate secure token: %v", err)
	}
	tokenMu.Lock()
	defer tokenMu.Unlock()
	viewerToken = hex.EncodeToString(buf)
	return viewerToken
}

func openExternalHandler(w http.ResponseWriter, r *http.Request) {
	if !checkToken(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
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
		// Bound the body before parsing: the largest stored field is
		// clamped to 8KB, so 64KB of form overhead is plenty.
		r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
		entry := devEntry{
			Type:     clampLen(r.FormValue("type"), 32),
			Message:  clampLen(r.FormValue("message"), 8192),
			URL:      clampLen(r.FormValue("url"), 2048),
			Method:   clampLen(r.FormValue("method"), 16),
			Duration: parseInt64(r.FormValue("duration")),
			Time:     parseInt64(r.FormValue("time")),
		}
		if s := strings.TrimSpace(r.FormValue("status")); s != "" {
			if n, err := strconv.Atoi(s); err == nil && n >= 0 && n <= 599 {
				entry.Status = n
			}
		}
		if entry.Time == 0 {
			entry.Time = time.Now().UnixMilli()
		}
		// Filter noisy external errors (archive.org BookReader etc.) that are not viewer bugs
		if entry.Type == "error" {
			if strings.Contains(entry.Message, "Cannot define multiple custom elements") || strings.Contains(entry.Message, "ia-sentry") || strings.Contains(entry.Message, "donation-banner") || strings.Contains(entry.Message, "SoundManager") || strings.Contains(entry.Message, "NotSupportedError") {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if strings.Contains(entry.URL, "archive.org") && (strings.Contains(entry.Message, "custom elements") || strings.Contains(entry.Message, "Sentry") || strings.Contains(entry.Message, "SoundManager")) {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		if entry.Type == "network" && strings.Contains(entry.URL, "archive.org") {
			w.WriteHeader(http.StatusNoContent)
			return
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

		// Newest first
		for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
			entries[i], entries[j] = entries[j], entries[i]
		}

		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		if err := enc.Encode(entries); err != nil {
			log.Printf("Warning: cannot write dev log response: %v", err)
		}

	case http.MethodDelete:
		if !checkToken(r) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		devMu.Lock()
		devLog = nil
		devMu.Unlock()
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Method not allowed", 405)
	}
}

var (
	printMu         sync.Mutex
	printStore      = map[string]string{}
	printOrder      = map[string]int64{}
	printSeq        int64
	printTotalBytes int
)

func printStoreHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}
	if !checkToken(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 5*1024*1024+1024)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if len(body) == 0 {
		http.Error(w, "missing body", http.StatusBadRequest)
		return
	}
	if len(body) > 5*1024*1024 {
		http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
		return
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		http.Error(w, "cannot generate id", 500)
		return
	}
	id := hex.EncodeToString(buf)
	printMu.Lock()
	printSeq++
	printStore[id] = string(body)
	printOrder[id] = printSeq
	printTotalBytes += len(body)
	const maxEntries = 20
	const maxTotalBytes = 20 * 5 * 1024 * 1024
	for len(printStore) > maxEntries || printTotalBytes > maxTotalBytes {
		var oldest string
		var oldestSeq int64 = 1<<62 - 1
		for k, seq := range printOrder {
			if seq < oldestSeq {
				oldestSeq = seq
				oldest = k
			}
		}
		if oldest == "" {
			break
		}
		if s, ok := printStore[oldest]; ok {
			printTotalBytes -= len(s)
			delete(printStore, oldest)
		}
		delete(printOrder, oldest)
		if oldest == id {
			break
		}
	}
	printMu.Unlock()
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, "/print/view?id="+url.QueryEscape(id))
}

func printViewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "missing id", 400)
		return
	}
	// IDs are hex strings issued by printStoreHandler (32 chars); accept
	// the previous 16-char form for in-flight entries from older runs.
	if len(id) != 32 && len(id) != 16 {
		http.Error(w, "invalid id", 400)
		return
	}
	for _, c := range id {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			http.Error(w, "invalid id", 400)
			return
		}
	}
	printMu.Lock()
	html, ok := printStore[id]
	printMu.Unlock()
	if !ok {
		http.Error(w, "not found", 404)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Ensure self-print script is present even if caller omitted it
	if !strings.Contains(html, "window.print") {
		html = strings.Replace(html, "</body>", "<script>setTimeout(function(){try{window.print();}catch(e){}},400);</script></body>", 1)
	}
	fmt.Fprint(w, html)
}

func devPageHandler(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	if !validLangs[lang] {
		// Accept partial match (e.g. "pt" -> "pt-BR")
		if lang != "" {
			for k := range validLangs {
				if strings.HasPrefix(k, lang) {
					lang = k
					break
				}
			}
		}
		if !validLangs[lang] {
			lang = ""
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	langJSON, _ := json.Marshal(lang)
	fmt.Fprint(w, `<!DOCTYPE html>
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
</style></head><body><script>
var loc=`+string(langJSON)+`;
var l={};
l['pt-BR']={console:'Console',network:'Rede',noErrors:'Nenhum erro encontrado.',noNetwork:'Nenhuma requisi\u00e7\u00e3o de rede capturada.',clear:'Limpar',title:'Ferramentas de Desenvolvedor'};
l['pt']=l['pt-BR'];
l['es-ES']={console:'Consola',network:'Red',noErrors:'No se capturaron errores.',noNetwork:'No se capturaron solicitudes de red.',clear:'Limpiar',title:'Herramientas de Desarrollador'};
l['es']=l['es-ES'];
var lu=l[loc]||l[loc.substring(0,2)]||{console:'Console',network:'Network',noErrors:'No errors captured.',noNetwork:'No network requests captured.',clear:'Clear',title:'DevTools'};
document.title=lu.title;
document.write('<div class="tabs"><div class="tab active" onclick="switchTab(0)">'+lu.console+'</div><div class="tab" onclick="switchTab(1)">'+lu.network+'</div><button class="btn" onclick="clearLog()">'+lu.clear+'</button></div><div class="content" id="console"></div><div class="content" id="network" style="display:none"></div>');
var log=[];
function switchTab(i){document.querySelectorAll('.tab').forEach(function(t,j){t.className=j==i?'tab active':'tab'});document.getElementById('console').style.display=i==0?'':'none';document.getElementById('network').style.display=i==1?'':'none'}
function clearLog(){var h={};try{var t=(parent&&parent.__ht_token)||window.__ht_token||sessionStorage.__ht_token||'';if(t)h['X-HT-Token']=t}catch(e){}fetch('/api/dev/log',{method:'DELETE',headers:h}).then(function(){log=[];render()}).catch(function(){})}
function fetchLog(){fetch('/api/dev/log').then(function(r){return r.json()}).then(function(entries){log=entries;render()}).catch(function(){})}
function render(){var c=document.getElementById('console'),n=document.getElementById('network');c.innerHTML='';n.innerHTML='';var errCount=0,netCount=0;for(var i=0;i<log.length;i++){var e=log[i];var d=new Date(e.time).toLocaleTimeString();if(e.type==='error'){errCount++;c.innerHTML+='<div class="entry entry-error"><span class="ts">'+d+'</span><span class="msg">'+esc(e.message)+'</span><br><span class="meta">'+esc(e.url)+'</span></div>'}else if(e.type==='network'){if(e.url.indexOf('/api/')>=0)continue;netCount++;var statusClass=e.status>=200&&e.status<300?'ok':'fail';n.innerHTML+='<div class="entry entry-network"><span class="ts">'+d+'</span><span class="url">'+esc(e.url)+'</span><br><span class="meta">'+esc(e.method)+' <span class="'+statusClass+'">'+e.status+'</span> '+(e.duration>0?e.duration+'ms':'')+'</span></div>'}}if(errCount===0)c.innerHTML='<div style="padding:8px;color:#666;font-style:italic">'+lu.noErrors+'</div>';if(netCount===0)n.innerHTML='<div style="padding:8px;color:#666;font-style:italic">'+lu.noNetwork+'</div>'}
function esc(s){if(!s)return'';return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;')}
setInterval(fetchLog,1000);
fetchLog();
</script></body></html>`)
}

func parseInt64(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

var dataDir string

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
	// Tighten permissions on pre-existing directories (history.csv and
	// friends contain browsing history): ignore errors on shared systems.
	_ = os.Chmod(dataDir, 0700)
}

func initHistory() {
	if dataDir == "" {
		historyFile = ""
		return
	}
	historyFile = filepath.Join(dataDir, "history.csv")
}

func initFavorites() {
	if dataDir == "" {
		favoritesFile = ""
		return
	}
	favoritesFile = filepath.Join(dataDir, "favorites.csv")
}

func initOptions() {
	if dataDir == "" {
		optionsFile = ""
		return
	}
	optionsFile = filepath.Join(dataDir, "options.bin")
}

func initUUID() {
	if dataDir == "" {
		uuidFile = ""
		return
	}
	uuidFile = filepath.Join(dataDir, "uuid.bin")
	if b, err := os.ReadFile(uuidFile); err == nil && len(b) == 16 {
		instanceUUID = b
		return
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		log.Printf("Warning: cannot generate UUID: %v", err)
		return
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	if err := os.WriteFile(uuidFile, buf, 0600); err != nil {
		log.Printf("Warning: cannot write UUID file: %v", err)
	}
	instanceUUID = buf
}

func optionsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		optionsMu.Lock()
		defer optionsMu.Unlock()
		data, err := readOptions()
		if err != nil {
			log.Printf("Warning: cannot read options: %v", err)
			data = savedOptions
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Printf("Warning: cannot write options response: %v", err)
		}

	case http.MethodPost:
		if !checkToken(r) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		// All fields are small scalars; bound the body before parsing.
		r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
		optionsMu.Lock()
		defer optionsMu.Unlock()
		data, err := readOptions()
		if err != nil {
			log.Printf("Warning: cannot read options: %v", err)
			data = savedOptions
		}
		if home := r.FormValue("home"); home != "" {
			if !isValidHomeOrLastPage(home) {
				home = "/index.html"
			}
			data.Home = home
		}
		if v := r.FormValue("lang"); v != "" && validLangs[v] {
			data.Lang = v
		}
		if v := r.FormValue("cal"); v != "" && validCals[v] {
			data.Cal = v
		}
		if v := r.FormValue("recreio"); v != "" && validRecreios[v] {
			data.Recreio = v
		}
		if v := r.FormValue("font"); v != "" && validFonts[v] {
			data.Font = v
		}
		if v := r.FormValue("mtobj"); v != "" && validMtObjs[v] {
			data.MtObj = v
		}
		if v := r.FormValue("tree_sex_colors"); v == "yes" || v == "no" {
			data.TreeSexColors = v
		}
		if v := r.FormValue("tree_dates"); v == "yes" || v == "no" {
			data.TreeDates = v
		}
		if v := r.FormValue("tree_order"); validTreeOrders[v] {
			data.TreeOrder = v
		}
		if v := r.FormValue("port"); v != "" {
			if p, err := strconv.Atoi(v); err == nil && p >= 1 && p <= 65535 {
				data.Port = v
			}
		}
		if v := r.FormValue("open_last_page"); v != "" {
			b := v == "1" || v == "true" || v == "on"
			data.OpenLastPage = b
			data.OpenLastPageSet = true
		}
		// The settings checkbox always submits the field, so an explicit
		// "1" hides the /metrics endpoint while an absent field (partial
		// updates such as mtobj) leaves the stored value untouched.
		if v := r.FormValue("metrics_disabled"); v != "" {
			data.MetricsDisabled = v == "1" || v == "true" || v == "on"
			data.MetricsDisabledSet = true
		} else if _, ok := r.Form["metrics_disabled"]; ok {
			data.MetricsDisabled = false
			data.MetricsDisabledSet = true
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
		if v := r.FormValue("my_name"); v != "" {
			data.MyName = clampLen(v, 128)
		} else if _, ok := r.Form["my_name"]; ok {
			data.MyName = ""
		}
		if err := writeOptionsLocked(data); err != nil {
			log.Printf("Warning: cannot write options: %v", err)
			http.Error(w, "Failed to save options", http.StatusInternalServerError)
			return
		}
		savedOptions = data
		rotateToken()
		w.Header().Set("X-HT-Next-Token", currentToken())
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Method not allowed", 405)
	}
}

func optionsPageHandler(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	cal := r.URL.Query().Get("cal")
	if !validLangs[lang] {
		lang = ""
	}
	if !validCals[cal] {
		cal = ""
	}

	optionsMu.Lock()
	data, err := readOptions()
	if err != nil {
		log.Printf("Warning: cannot read options: %v", err)
		data = savedOptions
	}
	optionsMu.Unlock()

	var curLang, curCal, curRecreio, curFont, curPort, curHome string
	if data.Lang != "" {
		curLang = data.Lang
	} else if lang != "" {
		curLang = lang
	} else {
		curLang = "en-US"
	}
	if data.Cal != "" {
		curCal = data.Cal
	} else if cal != "" {
		curCal = cal
	} else {
		curCal = "gregory"
	}
	if data.Recreio != "" {
		curRecreio = data.Recreio
	} else {
		curRecreio = "30"
	}
	if data.Font != "" {
		curFont = data.Font
	} else {
		curFont = "default"
	}
	// Re-validate everything that flows into the HTML/JS sink below.
	// readOptions already validates, but explicit checks here make the
	// safety local to this handler and visible to static analysis.
	if !validLangs[curLang] {
		curLang = "en-US"
	}
	if !validCals[curCal] {
		curCal = "gregory"
	}
	if !validRecreios[curRecreio] {
		curRecreio = "30"
	}
	if !validFonts[curFont] {
		curFont = "default"
	}
	curPort = data.Port
	if curPort != "" {
		if p, err := strconv.Atoi(curPort); err != nil || p < 1 || p > 65535 {
			curPort = ""
		} else {
			curPort = strconv.Itoa(p)
		}
	}
	curHome = data.Home
	if !isValidHomeOrLastPage(curHome) {
		curHome = "/index.html"
	}
	tlsCertVal := sanitizeLabelPath(data.TLSCert)
	tlsKeyVal := sanitizeLabelPath(data.TLSKey)
	curOpenLast := isOpenLastPage(data)
	curMetricsDisabled := data.MetricsDisabled

	defaultTLSDir := "/etc/historytracers/"
	if runtime.GOOS == "windows" {
		defaultTLSDir = "C:\\ProgramData\\historytracers\\"
	}

	// All JS string values are JSON-encoded (see jsString) so quotes,
	// backslashes and </script> sequences cannot break out of the literal.
	langJS := jsString(curLang)
	calJS := jsString(curCal)
	recJS := jsString(curRecreio)
	fontJSVal := jsString(curFont)
	portJS := jsString(curPort)
	homeJSVal := jsString(curHome)
	tlsCertJS := jsString(tlsCertVal)
	tlsKeyJS := jsString(tlsKeyVal)
	certDirJS := jsString(defaultTLSDir)
	tokenJSVal := jsString(currentToken())
	myNameJS := jsString(clampLen(data.MyName, 128))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>History Tracers</title>
<script>window.__ht_token=%s;</script>
<style>
*{box-sizing:border-box}
body{font-family:verdana,arial,helvetica;margin:20px;background:#f5f5f5;color:#333}
h2{color:#333;margin-bottom:16px}
.form-group{margin-bottom:14px}
label{display:block;font-weight:bold;margin-bottom:3px;color:#555;font-size:13px}
select,input[type=number],input[type=text]{width:280px;padding:5px 8px;border:1px solid #ccc;border-radius:3px;font:13px/1.4 sans-serif;background:#fff}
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
var cal=%s;
var L={};
L['pt-BR']={title:'Op\u00e7\u00f5es',langLabel:'Idioma',calLabel:'Calend\u00e1rio',recreioLabel:'Recreio',recreioM:'min',fontLabel:'Tamanho da letra',fontSmall:'Pequena',fontDefault:'Padr\u00e3o',fontLarge:'Grande',listenLabel:'Porta',homeLabel:'P\u00e1gina inicial',openLastLabel:'Abrir \u00faltima p\u00e1gina visitada ao iniciar',metricsDisableLabel:'Desativar o endpoint /metrics',myNameLabel:'Meu nome',tlsLabel:'Certificado TLS',tlsKeyLabel:'Chave TLS',tlsNote:'Rein\u00edcio necess\u00e1rio para aplicar',apply:'Aplicar',saved:'Op\u00e7\u00f5es salvas!',err:'Erro ao salvar: ',back:'\u00ab Voltar'};
L['pt']=L['pt-BR'];
L['es-ES']={title:'Opciones',langLabel:'Idioma',calLabel:'Calendario',recreioLabel:'Recreo',recreioM:'min',fontLabel:'Tama\u00f1o de letra',fontSmall:'Peque\u00f1a',fontDefault:'Predeterminada',fontLarge:'Grande',listenLabel:'Puerto',homeLabel:'P\u00e1gina de inicio',openLastLabel:'Abrir la \u00faltima p\u00e1gina visitada al iniciar',metricsDisableLabel:'Desactivar el endpoint /metrics',myNameLabel:'Mi nombre',tlsLabel:'Certificado TLS',tlsKeyLabel:'Clave TLS',tlsNote:'Reinicio necesario para aplicar',apply:'Aplicar',saved:'\u00a1Opciones guardadas!',err:'Error al guardar: ',back:'\u00ab Volver'};
L['es']=L['es-ES'];
L['en-US']={title:'Options',langLabel:'Language',calLabel:'Calendar',recreioLabel:'Break',recreioM:'min',fontLabel:'Letter size',fontSmall:'Small',fontDefault:'Default',fontLarge:'Large',listenLabel:'Listen port',homeLabel:'Home page',openLastLabel:'Open last visited page on startup',metricsDisableLabel:'Disable the /metrics endpoint',myNameLabel:'My Name',tlsLabel:'TLS Certificate',tlsKeyLabel:'TLS Key',tlsNote:'Restart required to apply',apply:'Apply',saved:'Options saved!',err:'Error saving: ',back:'\u00ab Go back'};
L['en']=L['en-US'];
var l=L[lang]||L[lang.substring(0,2)]||L['en-US'];
document.title=l.title;

var recVal=%s;
var fontVal=%s;
var portVal=%s;
var homeVal=%s;
var tlsCertVal=%s;
var tlsKeyVal=%s;
var certDir=%s;
var openLastVal=%v;
var metricsDisabledVal=%v;
var myNameVal=%s;
function escAttr(s){return String(s==null?'':s).replace(/&/g,'&amp;').replace(/"/g,'&quot;').replace(/</g,'&lt;').replace(/>/g,'&gt;')}
function escHtml(s){return String(s==null?'':s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;')}

var langNames={'en-US':'English (US)','pt-BR':'Portugu\u00eas (BR)','es-ES':'Espa\u00f1ol (ES)'};
var langs=['pt-BR','en-US','es-ES'];
var cals=['aymara','chinese','emesoamerican','french','gregory','hebrew','hispanic','inca','islamic','japanese','javanese','julian','mapuche','mesoamerican','persian','shaka'];
var recreios=[15,25,30,35,45,50,60];
var fonts=['small','default','large'];

var html='<h2>'+l.title+'</h2>';
html+='<div class="form-group"><label>'+l.langLabel+'</label><select id="opt_lang">';
for(var i=0;i<langs.length;i++){html+='<option value="'+langs[i]+'"'+(langs[i]===lang?' selected':'')+'>'+(langNames[langs[i]]||langs[i])+'</option>'}
html+='</select></div>';
html+='<div class="form-group"><label>'+l.calLabel+'</label><select id="opt_cal">';
for(var i=0;i<cals.length;i++){
	var sc=(function(){try{return parent.document.querySelector('#site_calendar option[value="'+cals[i]+'"]')}catch(e){return null}})();
	var label=sc?sc.textContent:cals[i].charAt(0).toUpperCase()+cals[i].slice(1);
	html+='<option value="'+cals[i]+'"'+(cals[i]===cal?' selected':'')+'>'+escHtml(label)+'</option>';
}
html+='</select></div>';
html+='<div class="form-group"><label>'+l.recreioLabel+'</label><select id="opt_rec">';
for(var i=0;i<recreios.length;i++){html+='<option value="'+recreios[i]+'"'+(String(recreios[i])===recVal?' selected':'')+'>'+recreios[i]+' '+l.recreioM+'</option>'}
html+='</select></div>';
html+='<div class="form-group"><label>'+l.fontLabel+'</label><select id="opt_font">';
var fontLabels={'small':l.fontSmall,'default':l.fontDefault,'large':l.fontLarge};
for(var i=0;i<fonts.length;i++){html+='<option value="'+fonts[i]+'"'+(fonts[i]===fontVal?' selected':'')+'>'+fontLabels[fonts[i]]+'</option>'}
html+='</select></div>';
html+='<div class="form-group"><label>'+l.listenLabel+'</label><input type="number" id="opt_port" min="1" max="65535" placeholder="-1" value="'+escAttr(portVal)+'"></div>';
html+='<div class="form-group"><label>'+l.homeLabel+'</label><input type="text" id="opt_home" readonly value="'+escAttr(homeVal)+'"></div>';
html+='<div class="form-group"><label><input type="checkbox" id="opt_open_last" '+(openLastVal?'checked':'')+'> '+l.openLastLabel+'</label></div>';
html+='<div class="form-group"><label><input type="checkbox" id="opt_metrics_disabled" '+(metricsDisabledVal?'checked':'')+'> '+l.metricsDisableLabel+'</label></div>';
html+='<div class="form-group"><label>'+l.tlsLabel+'</label><input type="text" id="opt_tls_cert" placeholder="'+escAttr(certDir)+'cert.pem" value="'+escAttr(tlsCertVal)+'"></div>';
html+='<div class="form-group"><label>'+l.tlsKeyLabel+'</label><input type="text" id="opt_tls_key" placeholder="'+escAttr(certDir)+'key.pem" value="'+escAttr(tlsKeyVal)+'"></div>';
html+='<div style="font-size:12px;color:#999;margin:-8px 0 14px 0">'+l.tlsNote+'</div>';
// The server-side value is authoritative: browser storage does not
// necessarily survive a viewer restart.
if(!myNameVal){try{myNameVal=localStorage.getItem('ht_my_name')||''}catch(e){}}
html+='<div class="form-group"><label>'+l.myNameLabel+'</label><input type="text" id="opt_my_name" placeholder="'+escAttr(l.myNameLabel)+'" value="'+escAttr(myNameVal)+'"></div>';
html+='<button class="btn" id="opt_apply">'+l.apply+'</button>';
html+='<div id="opt_status"></div>';
html+='<div class="back"><a href="#" id="opt_back">'+l.back+'</a></div>';
document.body.innerHTML=html;
// Go back to the page the options were opened from, keeping every
// parameter (class_content and tree pages need arg/people as well).
document.getElementById('opt_back').onclick=function(e){
	e.preventDefault();
	var bu;
	try{bu=new URL(parent.location.href);if(bu.origin!==window.location.origin||bu.pathname.indexOf('/api/')===0)throw 0;bu.pathname='/index.html'}catch(ex){bu=new URL(window.location.origin+'/index.html?page=main')}
	bu.searchParams.set('lang',lang);
	bu.searchParams.set('cal',cal);
	(parent.open||window.open)(bu.toString());
};

document.getElementById('opt_apply').onclick=function(){
	var nl=document.getElementById('opt_lang').value;
	var nc=document.getElementById('opt_cal').value;
	var nr=document.getElementById('opt_rec').value;
	var nf=document.getElementById('opt_font').value;
	var np=document.getElementById('opt_port').value;
	var nh=document.getElementById('opt_home').value||'/index.html';
	if(nh.indexOf('index.html')!==0&&nh.indexOf('/index.html')!==0){nh='/index.html'}
	var s=document.getElementById('opt_status');
	s.className='';s.textContent='...';
	var tc=document.getElementById('opt_tls_cert').value;
	var tk=document.getElementById('opt_tls_key').value;
	var hdr={'Content-Type':'application/x-www-form-urlencoded'};
	if(window.__ht_token)hdr['X-HT-Token']=window.__ht_token;
	var nm=document.getElementById('opt_my_name').value;
	try{localStorage.setItem('ht_my_name',nm)}catch(e){}
	var ol=document.getElementById('opt_open_last').checked?'1':'0';
	var md=document.getElementById('opt_metrics_disabled').checked?'1':'0';
	fetch('/api/options',{method:'POST',headers:hdr,body:'lang='+encodeURIComponent(nl)+'&cal='+encodeURIComponent(nc)+'&recreio='+encodeURIComponent(nr)+'&font='+encodeURIComponent(nf)+'&port='+encodeURIComponent(np)+'&home='+encodeURIComponent(nh)+'&tls_cert='+encodeURIComponent(tc)+'&tls_key='+encodeURIComponent(tk)+'&my_name='+encodeURIComponent(nm)+'&open_last_page='+ol+'&metrics_disabled='+md}).then(function(r){
		if(!r.ok)throw new Error(r.status);
		s.className='status';s.textContent=l.saved;
		try{var pu=new URL(parent.location.href);pu.searchParams.set('lang',nl);pu.searchParams.set('cal',nc);pu.searchParams.set('font',nf);parent.location.href=pu.toString()}catch(e){}
	}).catch(function(e){
		s.className='status error';s.textContent=l.err+e.message;
	});
};
</script>
</body></html>`, tokenJSVal, langJS, calJS, recJS, fontJSVal, portJS, homeJSVal, tlsCertJS, tlsKeyJS, certDirJS, curOpenLast, curMetricsDisabled, myNameJS)
}

func isOpenLastPage(d optionsData) bool {
	if !d.OpenLastPageSet {
		return true
	}
	return d.OpenLastPage
}

// metricsEndpointDisabled reports whether the /metrics endpoint is hidden.
// It stays hidden unless the user explicitly enables it in the options page.
func metricsEndpointDisabled() bool {
	optionsMu.Lock()
	defer optionsMu.Unlock()
	return !savedOptions.MetricsDisabledSet || savedOptions.MetricsDisabled
}

func validateOptions(data *optionsData) {
	if !validLangs[data.Lang] {
		data.Lang = ""
	}
	if !validCals[data.Cal] {
		data.Cal = ""
	}
	if !validRecreios[data.Recreio] {
		data.Recreio = ""
	}
	if !validFonts[data.Font] {
		data.Font = ""
	}
	if !validMtObjs[data.MtObj] {
		data.MtObj = ""
	}
	if data.TreeSexColors != "yes" && data.TreeSexColors != "no" {
		data.TreeSexColors = ""
	}
	if data.TreeDates != "yes" && data.TreeDates != "no" {
		data.TreeDates = ""
	}
	if !validTreeOrders[data.TreeOrder] {
		data.TreeOrder = ""
	}
	if data.Port != "" {
		if p, err := strconv.Atoi(data.Port); err != nil || p < 1 || p > 65535 {
			data.Port = ""
		}
	}
	if data.Home != "" {
		if !isValidHomeOrLastPage(data.Home) {
			data.Home = ""
		}
	}
	data.TLSCert = sanitizeLabelPath(clampLen(data.TLSCert, 1024))
	data.TLSKey = sanitizeLabelPath(clampLen(data.TLSKey, 1024))
	data.MyName = clampLen(data.MyName, 128)
	if (data.TLSCert != "") != (data.TLSKey != "") {
		data.TLSCert = ""
		data.TLSKey = ""
	}
	if !data.OpenLastPageSet {
		data.OpenLastPage = true
		data.OpenLastPageSet = true
	}
	if !data.MetricsDisabledSet {
		// /metrics is opt-in: hide it unless the user enabled it.
		data.MetricsDisabled = true
		data.MetricsDisabledSet = true
	}
	if data.LastPage != "" {
		if !isValidHomeOrLastPage(data.LastPage) {
			data.LastPage = ""
		} else {
			u, err := url.Parse(data.LastPage)
			if err != nil {
				data.LastPage = ""
			} else {
				pg := u.Query().Get("page")
				if pg != "" && !allowedPage(pg) {
					data.LastPage = ""
				}
			}
		}
	}
}

func readOptions() (optionsData, error) {
	var data optionsData
	if optionsFile == "" {
		validateOptions(&data)
		return data, nil
	}
	f, err := os.Open(optionsFile)
	if err != nil {
		if os.IsNotExist(err) {
			validateOptions(&data)
			return data, nil
		}
		return data, err
	}
	defer f.Close()
	if err := gob.NewDecoder(f).Decode(&data); err != nil {
		return data, err
	}
	validateOptions(&data)
	return data, nil
}

func writeOptionsLocked(data optionsData) error {
	if optionsFile == "" {
		return fmt.Errorf("no options file")
	}
	dir := filepath.Dir(optionsFile)
	tmp, err := os.CreateTemp(dir, "options-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if err := gob.NewEncoder(tmp).Encode(data); err != nil {
		tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, optionsFile); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func allowedPage(name string) bool {
	switch name {
	case "genealogical_map", "main", "acknowledgement", "partnership",
		"sources", "genealogical_faq", "genealogical_first_steps",
		"license", "contact", "physics", "philosophy", "historical_events",
		"biology", "chemistry", "history", "families", "myths_believes",
		"first_steps_menu", "first_steps", "first_steps_volume2", "shapes",
		"indigenous_who", "indigenous_time", "math_games", "online_games", "text_game", "historical_game", "board_game", "release",
		"texts", "literature", "atlas", "gallery", "documentation", "tree", "class_content":
		return true
	}
	return false
}

func safeContentKey(key string) bool {
	if key == "" || len(key) > 128 {
		return false
	}
	if key == "." || key == ".." || strings.HasPrefix(key, ".") {
		return false
	}
	if strings.Contains(key, "..") {
		return false
	}
	// Reject Windows reserved device names (CON, PRN, AUX, NUL, COM1-9,
	// LPT1-9): even with an appended extension they address the device
	// instead of a file (e.g. NUL.json reads the null device, CON.json
	// blocks waiting for console input).
	base := key
	if i := strings.IndexByte(key, '.'); i >= 0 {
		base = key[:i]
	}
	switch strings.ToUpper(base) {
	case "CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return false
	}
	// Allowlist: content file basenames (UUIDs and page slugs) only use
	// these characters. This rejects path separators (/ and \), drive
	// qualifiers (:), and anything else that could escape the language
	// directory on any OS.
	for i := 0; i < len(key); i++ {
		c := key[i]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '_' && c != '-' && c != '.' {
			return false
		}
	}
	return true
}

var contentTitleCache sync.Map // "lang|key" -> resolved title (may be "")

func resolveContentTitle(page, arg, lang string) string {
	key := arg
	if key == "" {
		key = page
	}
	if !safeContentKey(key) {
		return ""
	}
	cacheKey := lang + "|" + key
	if v, ok := contentTitleCache.Load(cacheKey); ok {
		return v.(string)
	}
	title := resolveContentTitleUncached(key, lang)
	contentTitleCache.Store(cacheKey, title)
	return title
}

func resolveContentTitleUncached(key, lang string) string {
	langs := []string{"en-US", "pt-BR", "es-ES"}
	if validLangs[lang] {
		withLang := []string{lang}
		for _, l := range langs {
			if l != lang {
				withLang = append(withLang, l)
			}
		}
		langs = withLang
	}
	// Titles come from the startup-built index (see getTitleIndex), so
	// user-controlled keys only ever perform map lookups and never reach
	// a filesystem path expression.
	idx := getTitleIndex()
	for _, l := range langs {
		if t, ok := idx[l+"|"+key]; ok && t != "" {
			return t
		}
	}
	return ""
}

var (
	titleIndexMu  sync.RWMutex
	titleIndexDir string
	titleIndexSet bool
	titleIndex    map[string]string // "lang|basename" -> title (header fallback)
)

// getTitleIndex returns the content-title index for the current contentDir,
// rebuilding it when contentDir changes.
func getTitleIndex() map[string]string {
	titleIndexMu.RLock()
	if titleIndexSet && titleIndexDir == contentDir {
		defer titleIndexMu.RUnlock()
		return titleIndex
	}
	titleIndexMu.RUnlock()
	titleIndexMu.Lock()
	defer titleIndexMu.Unlock()
	if titleIndexSet && titleIndexDir == contentDir {
		return titleIndex
	}
	titleIndex = buildTitleIndex(contentDir)
	titleIndexDir = contentDir
	titleIndexSet = true
	return titleIndex
}

// buildTitleIndex scans <dir>/lang/<lang>/*.json once and records each
// file's title (falling back to header). File names here come from the
// directory listing itself, not from user input.
func buildTitleIndex(dir string) map[string]string {
	idx := make(map[string]string)
	if dir == "" {
		return idx
	}
	for _, l := range []string{"en-US", "pt-BR", "es-ES"} {
		langDir := filepath.Join(dir, "lang", l)
		if ensureNoSymlink(dir, langDir) != nil {
			continue
		}
		entries, err := os.ReadDir(langDir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
				continue
			}
			name := e.Name()
			if !strings.HasSuffix(name, ".json") {
				continue
			}
			key := strings.TrimSuffix(name, ".json")
			if !safeContentKey(key) {
				continue
			}
			ck := l + "|" + key
			if _, done := idx[ck]; done {
				continue
			}
			b, err := readContentFile(dir, "lang", l, name)
			if err != nil {
				continue
			}
			var data map[string]interface{}
			if err := json.Unmarshal(b, &data); err != nil {
				continue
			}
			if title, ok := data["title"].(string); ok && title != "" {
				idx[ck] = title
				continue
			}
			if header, ok := data["header"].(string); ok && header != "" {
				idx[ck] = header
			}
		}
	}
	return idx
}

func contentTitle(page, arg, lang, stored string) string {
	if t := resolveContentTitle(page, arg, lang); t != "" {
		return t
	}
	return stored
}

func historyAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}
	if !checkToken(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if historyFile == "" {
		http.Error(w, "History not available", 500)
		return
	}
	// All fields are small scalars; bound the body before parsing.
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	page := r.FormValue("page")
	if !allowedPage(page) {
		http.Error(w, "Invalid page", 400)
		return
	}
	arg := clampLen(r.FormValue("arg"), 256)
	people := clampLen(r.FormValue("people"), 256)
	// person_id selects a person inside a tree page. It is set by the site
	// with history.replaceState after the page loads, and it must be kept in
	// the last page so the viewer reopens on the same person.
	personID := r.FormValue("person_id")
	if !validPersonID(personID) {
		personID = ""
	}
	lang := r.FormValue("lang")
	if !validLangs[lang] {
		lang = ""
	}
	storedTitle := clampLen(r.FormValue("title"), 512)
	title := contentTitle(page, arg, lang, storedTitle)
	cal := r.FormValue("cal")
	if !validCals[cal] {
		cal = ""
	}
	now := time.Now().Unix()

	historyMu.Lock()

	entries := readHistoryLocked()
	// Remove existing entry with the same page+arg+people to avoid duplicates
	key := page + "|" + arg + "|" + people
	for i, e := range entries {
		if e.Page+"|"+e.ArgUUID+"|"+e.People == key {
			entries = append(entries[:i], entries[i+1:]...)
			break
		}
	}
	entries = append(entries, historyEntry{Page: page, ArgUUID: arg, People: people, Time: now, Title: title, Lang: lang, Cal: cal})
	if len(entries) > 256 {
		entries = entries[len(entries)-256:]
	}
	if err := writeHistoryLocked(entries); err != nil {
		log.Printf("Warning: cannot write history.csv: %v", err)
	}
	rotateToken()
	nextToken := currentToken()

	historyMu.Unlock()

	// Persist last visited page for startup restore (outside the historyMu
	// critical section to keep lock ordering simple: never hold historyMu
	// while acquiring optionsMu).
	optionsMu.Lock()
	data, err := readOptions()
	if err != nil {
		log.Printf("Warning: cannot read options: %v", err)
		data = savedOptions
	}
	last := "/index.html?page=" + url.QueryEscape(page)
	if arg != "" {
		last += "&arg=" + url.QueryEscape(arg)
	}
	if people != "" {
		last += "&people=" + url.QueryEscape(people)
	}
	if personID != "" {
		last += "&person_id=" + url.QueryEscape(personID)
	}
	if lang != "" {
		last += "&lang=" + url.QueryEscape(lang)
	}
	if cal != "" {
		last += "&cal=" + url.QueryEscape(cal)
	}
	data.LastPage = last
	if err := writeOptionsLocked(data); err != nil {
		log.Printf("Warning: cannot write options: %v", err)
	} else {
		savedOptions = data
	}
	optionsMu.Unlock()

	w.Header().Set("X-HT-Next-Token", nextToken)
	w.WriteHeader(http.StatusNoContent)
}

func historyListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}
	historyMu.Lock()
	defer historyMu.Unlock()

	entries := readHistoryLocked()
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Time > entries[j].Time
	})

	for i := range entries {
		entries[i].Title = contentTitle(entries[i].Page, entries[i].ArgUUID, entries[i].Lang, entries[i].Title)
	}

	// Encode an empty list as [] rather than null: the viewer chrome reads
	// entries.length and would otherwise fail on an empty list.
	if entries == nil {
		entries = []historyEntry{}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(entries); err != nil {
		log.Printf("Warning: cannot write history list response: %v", err)
	}
}

func historyPageHandler(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	cal := r.URL.Query().Get("cal")
	if !validLangs[lang] {
		lang = ""
	}
	if !validCals[cal] {
		cal = ""
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>History Tracers</title>
<style>
body{font-family:verdana,arial,helvetica;margin:20px;background:#f5f5f5}
h2{color:#333}
table{border-collapse:collapse;width:100%%;background:#fff;box-shadow:0 2px 8px rgba(0,0,0,0.1)}
th,td{padding:8px 12px;text-align:left;border-bottom:1px solid #ddd;font-size:13px}
th{background:#555;color:#fff}
tr:hover{background:#f0f0f0}
a{color:#06c;text-decoration:none}
a:hover{text-decoration:underline}
.empty{color:#999;font-style:italic;padding:20px}
</style></head><body>
<h2 id="title"></h2>
<div id="hist"></div>
<script>
window.__ht_token=%s;
var loc=%s||window.__ht_lang||(parent.__ht_lang)||(function(){try{return parent.document.querySelector('#site_language').value}catch(e){return''}})()||'en-US';
var cal=%s||window.__ht_cal||(parent.__ht_cal)||(function(){try{return parent.document.querySelector('#site_calendar').value}catch(e){return''}})()||'gregory';
var L={};
L['pt-BR']={title:'Historiador — Hist\u00f3rico Completo',empty:'(vazio)',err:'Erro ao carregar hist\u00f3rico.',num:'#',page:'P\u00e1gina',titleCol:'T\u00edtulo',langCol:'Idioma',dtCol:'Data/Hora'};
L['pt']=L['pt-BR'];
L['es-ES']={title:'History Tracers — Historial Completo',empty:'(vac\u00edo)',err:'Error al cargar el historial.',num:'#',page:'P\u00e1gina',titleCol:'T\u00edtulo',langCol:'Idioma',dtCol:'Fecha/Hora'};
L['es']=L['es-ES'];
L['en-US']={title:'History Tracers — Full History',empty:'(empty)',err:'Error loading history.',num:'#',page:'Page',titleCol:'Title',langCol:'Language',dtCol:'Date/Time'};
L['en']=L['en-US'];
var l=L[loc]||L[loc.substring(0,2)]||L['en-US'];
document.getElementById('title').textContent=l.title;
fetch('/api/history/list').then(function(r){return r.json()}).then(function(entries){
	var h=document.getElementById('hist');
	if(!entries||entries.length===0){h.innerHTML='<p class="empty">'+l.empty+'</p>';return}
	var t='<table><tr><th>'+l.num+'</th><th>'+l.page+'</th><th>'+l.titleCol+'</th><th>'+l.langCol+'</th><th>'+l.dtCol+'</th></tr>';
	for(var i=0;i<entries.length;i++){
		var e=entries[i];
		var href=window.location.origin+'/index.html?page='+encodeURIComponent(e.page);
		if(e.arg)href+='&arg='+encodeURIComponent(e.arg);
		if(e.people)href+='&people='+encodeURIComponent(e.people);
		if(e.lang)href+='&lang='+encodeURIComponent(e.lang);
		if(e.cal)href+='&cal='+encodeURIComponent(e.cal);
		var label=e.title||e.page;
		if(!e.title){
			if(e.arg&&e.page!=='families'){label=e.arg.substring(0,32);if(e.arg.length>32)label+='\u2026'}
			else if(e.people){label=e.people.substring(0,32);if(e.people.length>32)label+='\u2026'}
		}
		var dt='';
		try{dt=parent.htConvertDate(cal,loc,e.time)}catch(ex){try{dt=new Date(e.time*1000).toLocaleString(loc)}catch(ex2){dt=''}}
		t+='<tr><td>'+(i+1)+'</td><td>'+escapeHtml(e.page)+'</td><td><a href="'+escapeHtml(href)+'" data-title="'+escapeHtml(label)+'" onclick="event.preventDefault();recordHistory(this.getAttribute(\'href\'),this.dataset.title);(parent.open||window.open)(this.href)">'+escapeHtml(label)+'</a></td><td>'+(e.lang||'-')+'</td><td>'+escapeHtml(dt)+'</td></tr>';
	}
	t+='</table>';
	h.innerHTML=t;
}).catch(function(){document.getElementById('hist').innerHTML='<p class="empty">'+l.err+'</p>'});
function recordHistory(url,title){
	try{var u=new URL(url);var p=u.searchParams.get('page');if(!p)return;var a=u.searchParams.get('arg')||'';var pp=u.searchParams.get('people')||'';var tk=window.__ht_token||'';try{if(!tk)tk=sessionStorage.__ht_token}catch(ex){}fetch('/api/history/add',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','X-HT-Token':tk},body:'page='+encodeURIComponent(p)+'&arg='+encodeURIComponent(a)+'&people='+encodeURIComponent(pp)+'&title='+encodeURIComponent(title||'')+'&lang='+encodeURIComponent(u.searchParams.get('lang')||'')+'&cal='+encodeURIComponent(u.searchParams.get('cal')||'')})}catch(e){}
}
function escapeHtml(s){if(!s)return'';return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;')}
</script>
</body></html>`, jsString(currentToken()), jsString(lang), jsString(cal))
}

func favoritesAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}
	if !checkToken(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if favoritesFile == "" {
		http.Error(w, "Favorites not available", 500)
		return
	}
	// All fields are small scalars; bound the body before parsing.
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	page := r.FormValue("page")
	if !allowedPage(page) {
		http.Error(w, "Invalid page", 400)
		return
	}
	arg := clampLen(r.FormValue("arg"), 256)
	people := clampLen(r.FormValue("people"), 256)
	lang := r.FormValue("lang")
	if !validLangs[lang] {
		lang = ""
	}
	title := contentTitle(page, arg, lang, clampLen(r.FormValue("title"), 512))
	cal := r.FormValue("cal")
	if !validCals[cal] {
		cal = ""
	}

	favoritesMu.Lock()
	defer favoritesMu.Unlock()

	entries := readFavoritesLocked()
	// Toggle: if exists with same page+arg+people, remove it; otherwise add
	key := page + "|" + arg + "|" + people
	found := -1
	for i, e := range entries {
		if e.Page+"|"+e.ArgUUID+"|"+e.People == key {
			found = i
			break
		}
	}
	if found >= 0 {
		entries = append(entries[:found], entries[found+1:]...)
	} else {
		entries = append(entries, historyEntry{
			Page: page, ArgUUID: arg, People: people,
			Time: time.Now().Unix(), Title: title, Lang: lang, Cal: cal,
		})
	}
	if err := writeFavoritesLocked(entries); err != nil {
		log.Printf("Warning: cannot write favorites.csv: %v", err)
	}
	rotateToken()
	w.Header().Set("X-HT-Next-Token", currentToken())
}

func favoritesListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}
	favoritesMu.Lock()
	defer favoritesMu.Unlock()

	entries := readFavoritesLocked()
	// Sort newest first
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Time > entries[j].Time
	})

	for i := range entries {
		entries[i].Title = contentTitle(entries[i].Page, entries[i].ArgUUID, entries[i].Lang, entries[i].Title)
	}

	// Encode an empty list as [] rather than null: the viewer chrome reads
	// entries.length and would otherwise fail on an empty list.
	if entries == nil {
		entries = []historyEntry{}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(entries); err != nil {
		log.Printf("Warning: cannot write favorites list response: %v", err)
	}
}

func favoritesPageHandler(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	cal := r.URL.Query().Get("cal")
	if !validLangs[lang] {
		lang = ""
	}
	if !validCals[cal] {
		cal = ""
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>History Tracers</title>
<style>
body{font-family:verdana,arial,helvetica;margin:20px;background:#f5f5f5}
h2{color:#333}
table{border-collapse:collapse;width:100%%;background:#fff;box-shadow:0 2px 8px rgba(0,0,0,0.1)}
th,td{padding:8px 12px;text-align:left;border-bottom:1px solid #ddd;font-size:13px}
th{background:#555;color:#fff}
tr:hover{background:#f0f0f0}
a{color:#06c;text-decoration:none}
a:hover{text-decoration:underline}
.empty{color:#999;font-style:italic;padding:20px}
</style></head><body>
<h2 id="title"></h2>
<div id="favs"></div>
<script>
var loc=%s||window.__ht_lang||(parent.__ht_lang)||(function(){try{return parent.document.querySelector('#site_language').value}catch(e){return''}})()||'en-US';
var cal=%s||window.__ht_cal||(parent.__ht_cal)||(function(){try{return parent.document.querySelector('#site_calendar').value}catch(e){return''}})()||'gregory';
var L={};
L['pt-BR']={title:'Historiador — Favoritos',empty:'(vazio)',err:'Erro ao carregar favoritos.',num:'#',page:'P\u00e1gina',titleCol:'T\u00edtulo',langCol:'Idioma',dtCol:'Data/Hora'};
L['pt']=L['pt-BR'];
L['es-ES']={title:'History Tracers — Favoritos',empty:'(vac\u00edo)',err:'Error al cargar favoritos.',num:'#',page:'P\u00e1gina',titleCol:'T\u00edtulo',langCol:'Idioma',dtCol:'Fecha/Hora'};
L['es']=L['es-ES'];
L['en-US']={title:'History Tracers — Favorites',empty:'(empty)',err:'Error loading favorites.',num:'#',page:'Page',titleCol:'Title',langCol:'Language',dtCol:'Date/Time'};
L['en']=L['en-US'];
var l=L[loc]||L[loc.substring(0,2)]||L['en-US'];
document.getElementById('title').textContent=l.title;
fetch('/api/favorites/list').then(function(r){return r.json()}).then(function(entries){
	var h=document.getElementById('favs');
	if(!entries||entries.length===0){h.innerHTML='<p class="empty">'+l.empty+'</p>';return}
	var t='<table><tr><th>'+l.num+'</th><th>'+l.page+'</th><th>'+l.titleCol+'</th><th>'+l.langCol+'</th><th>'+l.dtCol+'</th></tr>';
	for(var i=0;i<entries.length;i++){
		var e=entries[i];
		var href=window.location.origin+'/index.html?page='+encodeURIComponent(e.page);
		if(e.arg)href+='&arg='+encodeURIComponent(e.arg);
		if(e.people)href+='&people='+encodeURIComponent(e.people);
		if(e.lang)href+='&lang='+encodeURIComponent(e.lang);
		if(e.cal)href+='&cal='+encodeURIComponent(e.cal);
		var label=e.title||e.page;
		if(!e.title){
			if(e.arg&&e.page!=='families'){label=e.arg.substring(0,32);if(e.arg.length>32)label+='\u2026'}
			else if(e.people){label=e.people.substring(0,32);if(e.people.length>32)label+='\u2026'}
		}
		var dt='';
		try{dt=parent.htConvertDate(cal,loc,e.time)}catch(ex){try{dt=new Date(e.time*1000).toLocaleString(loc)}catch(ex2){dt=''}}
		t+='<tr><td>'+(i+1)+'</td><td>'+escapeHtml(e.page)+'</td><td><a href="'+escapeHtml(href)+'" onclick="event.preventDefault();(parent.open||window.open)(this.href)">'+escapeHtml(label)+'</a></td><td>'+(e.lang||'-')+'</td><td>'+escapeHtml(dt)+'</td></tr>';
	}
	t+='</table>';
	h.innerHTML=t;
}).catch(function(){document.getElementById('favs').innerHTML='<p class="empty">'+l.err+'</p>'});
function escapeHtml(s){if(!s)return'';return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;')}
</script>
</body></html>`, jsString(lang), jsString(cal))
}

func readFavoritesLocked() []historyEntry {
	return readEntriesCSV(favoritesFile, "favorites.csv", 0)
}

func writeFavoritesLocked(entries []historyEntry) error {
	return writeEntriesCSV(favoritesFile, entries)
}

func readHistoryLocked() []historyEntry {
	return readEntriesCSV(historyFile, "history.csv", 256)
}

func writeHistoryLocked(entries []historyEntry) error {
	return writeEntriesCSV(historyFile, entries)
}

// readEntriesCSV loads history/favorites rows. Rows written by older
// versions have fewer columns (4-6) than current ones (7), so the column
// count is not fixed: with the csv package default, the first row would set
// it and a later row of a different width would fail the whole read,
// returning nothing; the next write would then replace the file with a
// single entry. A malformed row is skipped instead of discarding the rest.
// keep > 0 retains only the newest keep rows.
func readEntriesCSV(file, label string, keep int) []historyEntry {
	if file == "" {
		return nil
	}
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()

	rd := csv.NewReader(f)
	rd.FieldsPerRecord = -1
	var entries []historyEntry
	for {
		rec, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			var perr *csv.ParseError
			if errors.As(err, &perr) {
				log.Printf("Warning: skipping malformed row in %s: %v", label, err)
				continue
			}
			log.Printf("Warning: cannot read %s: %v", label, err)
			break
		}
		if len(rec) < 4 || !allowedPage(rec[0]) {
			continue
		}
		e := historyEntry{Page: rec[0], ArgUUID: rec[1], People: rec[2], Time: parseInt64(rec[3])}
		if len(rec) >= 5 {
			e.Title = rec[4]
		}
		if len(rec) >= 6 {
			e.Lang = rec[5]
		}
		if len(rec) >= 7 {
			e.Cal = rec[6]
		}
		entries = append(entries, e)
	}
	if keep > 0 && len(entries) > keep {
		entries = entries[len(entries)-keep:]
	}
	return entries
}

// writeEntriesCSV replaces file atomically (temporary file + rename, as
// writeOptionsLocked does) so a crash or a full disk mid-write cannot leave
// a truncated history or favorites list behind.
func writeEntriesCSV(file string, entries []historyEntry) error {
	tmp, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+"-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	fail := func(err error) error {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	w := csv.NewWriter(tmp)
	for _, e := range entries {
		if err := w.Write([]string{e.Page, e.ArgUUID, e.People, strconv.FormatInt(e.Time, 10), e.Title, e.Lang, e.Cal}); err != nil {
			return fail(err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return fail(err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, file); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// ensureNoSymlink checks that target lies inside base and that none of its
// existing path components below base is a symbolic link. Following symlinks
// would let a link placed in the content directory expose any file on disk,
// so they are refused instead of resolved. base itself (the -dir/-path the
// viewer was started with) is trusted as given.
func ensureNoSymlink(base, target string) error {
	absBase, err := filepath.Abs(base)
	if err != nil {
		return err
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("path outside content directory")
	}
	if rel == "." {
		return nil
	}
	cur := absBase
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
			return err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symbolic links are not allowed: %s", filepath.ToSlash(rel))
		}
	}
	return nil
}

// ensureFinalTargetNotSymlink re-checks the last path component immediately
// before it is opened. ensureNoSymlink validates every component earlier, but
// a checked file can be replaced by a symlink before the final open; refusing
// a symlink at that point keeps the open from following it. Full race-proofing
// is not attempted here.
func ensureFinalTargetNotSymlink(full string) error {
	fi, err := os.Lstat(full)
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("symbolic links are not allowed: %s", filepath.ToSlash(full))
	}
	return nil
}

// readContentFile reads a file below contentDir, refusing symlinks.
func readContentFile(dir string, elem ...string) ([]byte, error) {
	full := filepath.Join(append([]string{dir}, elem...)...)
	if err := ensureNoSymlink(dir, full); err != nil {
		return nil, err
	}
	if err := ensureFinalTargetNotSymlink(full); err != nil {
		return nil, err
	}
	return os.ReadFile(full)
}

// contentIndexAvailable reports whether <contentDir>/index.html exists as a
// regular file reached without symlinks.
func contentIndexAvailable() bool {
	full := filepath.Join(contentDir, "index.html")
	if ensureNoSymlink(contentDir, full) != nil {
		return false
	}
	fi, err := os.Lstat(full)
	return err == nil && fi.Mode().IsRegular()
}

// projectFiles maps every URL path served from the content directory to the
// on-disk path recorded while scanning it. The value never derives from a
// request, so serving a file looks up a path computed here instead of
// building one from the request path.
var projectFiles map[string]string

func initProjectFiles() {
	projectFiles = make(map[string]string)
	err := filepath.Walk(contentDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// Walk uses Lstat: symlinked directories are never entered, and
		// symlinked files are skipped so they are never served.
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(contentDir, path)
		if err != nil {
			return nil
		}
		projectFiles["/"+filepath.ToSlash(rel)] = path
		return nil
	})
	if err != nil {
		log.Printf("Warning: cannot scan %s: %v", contentDir, err)
	}
}

func isAllowedProjectFile(name string) bool {
	clean := path.Clean(name)
	if _, ok := projectFiles[clean]; ok {
		return true
	}
	// Allow directory listing for root so FileServer can find index.html
	if clean == "/" || clean == "." {
		return true
	}
	// http.FileServer may request bare filename for root directory
	if clean == "index.html" {
		if _, ok := projectFiles["/index.html"]; ok {
			return true
		}
	}
	return false
}

// projectFilePath returns the on-disk path recorded for an allowed request
// path. Lookups go through projectFiles, so a request that tries to escape
// the content directory (or asks for any file that was not shipped with it)
// yields no path at all.
func projectFilePath(name string) (string, bool) {
	full, ok := projectFiles[path.Clean(name)]
	if !ok || ensureNoSymlink(contentDir, full) != nil {
		return "", false
	}
	if ensureFinalTargetNotSymlink(full) != nil {
		return "", false
	}
	return full, true
}

type projectFS struct{}

func (projectFS) Open(name string) (http.File, error) {
	if !isAllowedProjectFile(name) {
		return nil, os.ErrNotExist
	}
	// Re-check at open time: a scanned file could since have been replaced
	// by a symlink, and http.Dir would follow it.
	full := filepath.Join(contentDir, filepath.FromSlash(path.Clean("/"+name)))
	if err := ensureNoSymlink(contentDir, full); err != nil {
		return nil, os.ErrNotExist
	}
	// The content directory itself is trusted (ensureNoSymlink skips it for
	// rel == "."), so only guard the final target for paths below it.
	if full != filepath.Clean(contentDir) {
		if err := ensureFinalTargetNotSymlink(full); err != nil {
			return nil, os.ErrNotExist
		}
	}
	return http.Dir(contentDir).Open(name)
}

func main() {
	port := flag.Int("port", 0, "HTTP port (1-65535, or 0 = random available)")
	pathFlag := flag.String("path", "", "Content directory (overrides -dir when set)")
	dir := flag.String("dir", "www", "Content directory to serve")
	lang := flag.String("lang", "", "Initial language (e.g. en-US, pt-BR, es-ES)")
	cal := flag.String("calendar", "",
		"Initial calendar (e.g. gregory, julian, hebrew, islamic, persian, french, shaka, hispanic, mesoamerican, emesoamerican, aymara, mapuche, inca, chinese, javanese, japanese)")
	font := flag.String("font", "",
		"Initial letter size (e.g. small, default, large)")
	class := flag.String("class", "", "Initial class content UUID (e.g. d290f1ee-6c54-4b01-90e6-d701748f0851)")
	logFile := flag.String("log", "", "File to write access logs (default: no access log)")
	tlsCert := flag.String("tls-cert", "", "TLS certificate file (enables HTTPS)")
	tlsKey := flag.String("tls-key", "", "TLS key file (enables HTTPS)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: historytracers [options]\n\nOptions:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	portSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			portSet = true
		}
	})

	// Hide the Windows console only after the flags have been parsed, so that
	// -h/-help and flag errors are still printed to the terminal.
	hideConsole()

	if *font != "" && !validFonts[*font] {
		*font = ""
	}

	contentDir = *dir
	if *pathFlag != "" {
		contentDir = *pathFlag
	}
	tlsCertFile = *tlsCert
	tlsKeyFile = *tlsKey
	if (tlsCertFile != "") != (tlsKeyFile != "") {
		log.Fatalf("Both -tls-cert and -tls-key must be specified together")
	}
	useTLS = tlsCertFile != "" && tlsKeyFile != ""
	initProjectFiles()

	if *logFile != "" {
		f, err := os.OpenFile(*logFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		if err != nil {
			log.Fatalf("Cannot open log file: %v", err)
		}
		accessLog = log.New(f, "", log.LstdFlags)
	} else {
		accessLog = log.New(io.Discard, "", log.LstdFlags)
	}

	initDataDir()
	initUUID()
	initOptions()
	if data, err := readOptions(); err != nil {
		log.Printf("Warning: cannot read options: %v", err)
		validateOptions(&data)
		savedOptions = data
	} else {
		savedOptions = data
	}

	tlsFromCLI := useTLS
	// Apply saved TLS options if not overridden by CLI
	if tlsCertFile == "" && savedOptions.TLSCert != "" {
		tlsCertFile = savedOptions.TLSCert
	}
	if tlsKeyFile == "" && savedOptions.TLSKey != "" {
		tlsKeyFile = savedOptions.TLSKey
	}
	useTLS = tlsCertFile != "" && tlsKeyFile != ""
	// Check the certificate before building the page URL. A failure used to
	// surface only inside the server goroutine (log.Fatalf after the window
	// had opened), so a bad path saved in the options page made the viewer
	// exit on every start, with no way to reach that page and fix it.
	if useTLS {
		if _, err := tls.LoadX509KeyPair(tlsCertFile, tlsKeyFile); err != nil {
			if tlsFromCLI {
				log.Fatalf("Cannot load TLS certificate/key: %v", err)
			}
			log.Printf("Warning: cannot load the saved TLS certificate/key (%v); serving over HTTP", err)
			tlsCertFile, tlsKeyFile = "", ""
			useTLS = false
		}
	}

	if *lang == "" && savedOptions.Lang != "" {
		*lang = savedOptions.Lang
	}
	if *cal == "" && savedOptions.Cal != "" {
		*cal = savedOptions.Cal
	}
	if *font == "" && savedOptions.Font != "" {
		*font = savedOptions.Font
	}
	if !portSet && savedOptions.Port != "" {
		if p, err := strconv.Atoi(savedOptions.Port); err == nil && p >= 1 && p <= 65535 {
			*port = p
		}
	}
	// Keep the listener open from here on: probing a port and binding it
	// again later lets another process take it in between.
	ln := listenLoopback(*port)
	addr := ln.Addr().String()
	if *class != "" {
		pageURL = buildPageURL(addr, *class, *lang, *cal, *font)
	} else if isOpenLastPage(savedOptions) && savedOptions.LastPage != "" {
		if isValidHomeOrLastPage(savedOptions.LastPage) {
			if u2, err := url.Parse(savedOptions.LastPage); err == nil {
				pg := u2.Query().Get("page")
				if pg == "" || allowedPage(pg) {
					lp := savedOptions.LastPage
					if !strings.HasPrefix(lp, "/") {
						lp = "/" + lp
					}
					scheme := "http"
					if useTLS {
						scheme = "https"
					}
					pageURL = fmt.Sprintf("%s://%s%s", scheme, addr, lp)
				} else {
					pageURL = buildPageURL(addr, "", *lang, *cal, *font)
				}
			} else {
				pageURL = buildPageURL(addr, "", *lang, *cal, *font)
			}
		} else {
			pageURL = buildPageURL(addr, "", *lang, *cal, *font)
		}
	} else if savedOptions.Home != "" && isValidHomeOrLastPage(savedOptions.Home) {
		trimmed := strings.TrimLeft(savedOptions.Home, "/")
		scheme := "http"
		if useTLS {
			scheme = "https"
		}
		u := fmt.Sprintf("%s://%s/%s", scheme, addr, trimmed)
		sep := "?"
		if strings.Contains(trimmed, "?") {
			sep = "&"
		}
		if *lang != "" {
			u += sep + "lang=" + url.QueryEscape(*lang)
			sep = "&"
		}
		if *cal != "" {
			u += sep + "cal=" + url.QueryEscape(*cal)
			sep = "&"
		}
		if *font != "" {
			u += sep + "font=" + url.QueryEscape(*font)
		}
		pageURL = u
	} else {
		pageURL = buildPageURL(addr, "", *lang, *cal, *font)
	}

	// Bust the webview cache when the content changes (see addContentVersion).
	pageURL = addContentVersion(pageURL, contentVersion(contentDir))

	if *lang != "" && !validLangs[*lang] {
		*lang = ""
	}
	if *cal != "" && !validCals[*cal] {
		*cal = ""
	}
	if *lang != "" {
		langJS := "window.__ht_lang=" + jsString(*lang) + ";"
		welcomePage = langJS + welcomePage
		addressBarJS = langJS + addressBarJS
	}
	if *cal != "" {
		calJS := "window.__ht_cal=" + jsString(*cal) + ";"
		welcomePage = calJS + welcomePage
		addressBarJS = calJS + addressBarJS
	}
	if *font != "" {
		fontJS := "window.__ht_font=" + jsString(*font) + ";"
		welcomePage = fontJS + welcomePage
		addressBarJS = fontJS + addressBarJS
	}
	if savedOptions.MtObj != "" && validMtObjs[savedOptions.MtObj] {
		mtobjJS := "window.__ht_mtobj=" + jsString(savedOptions.MtObj) + ";"
		welcomePage = mtobjJS + welcomePage
		addressBarJS = mtobjJS + addressBarJS
	}
	if savedOptions.Home != "" {
		safeHome := sanitizeLabelPath(savedOptions.Home)
		if safeHome != "" && isValidHomeOrLastPage(safeHome) {
			homeJS := "window.__ht_home=" + jsString(safeHome) + ";"
			welcomePage = homeJS + welcomePage
			addressBarJS = homeJS + addressBarJS
		}
	}
	{
		rotateToken()
		tokenJS := "window.__ht_token=" + jsString(currentToken()) + ";"
		welcomePage = tokenJS + welcomePage
		addressBarJS = tokenJS + addressBarJS
	}

	initHistory()
	initFavorites()

	mux := newMux()

	srv = &http.Server{Handler: requireAPIToken(mux)}

	go func() {
		var err error
		if useTLS {
			err = srv.ServeTLS(ln, tlsCertFile, tlsKeyFile)
		} else {
			err = srv.Serve(ln)
		}
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	fmt.Printf("HistoryTracers Viewer  %s\n", pageURL)

	runWindow()

	srv.Close()
	fmt.Println("Stopped.")
}

func buildPageURL(addr, class, lang, cal, font string) string {
	scheme := "http"
	if useTLS {
		scheme = "https"
	}
	u := fmt.Sprintf("%s://%s/index.html", scheme, addr)
	sep := "?"
	if class != "" {
		u += sep + "page=class_content&arg=" + url.QueryEscape(class)
		sep = "&"
	}
	if lang != "" {
		u += sep + "lang=" + url.QueryEscape(lang)
		sep = "&"
	}
	if cal != "" {
		u += sep + "cal=" + url.QueryEscape(cal)
		sep = "&"
	}
	if font != "" {
		u += sep + "font=" + url.QueryEscape(font)
	}
	return u
}

// contentVersion fingerprints the served content. The generated index.html
// embeds the cache-busting stamps of every asset (?v=...), so hashing it gives
// a value that changes whenever the content is rebuilt or updated.
func contentVersion(dir string) string {
	if dir == "" {
		return ""
	}
	b, err := readContentFile(dir, "index.html")
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:12]
}

// addContentVersion adds or updates v=<version> in the initial page URL. The
// webview keeps an HTTP cache between runs, and index.html itself is requested
// without a query string, so without this the cache could keep serving the
// previous build's HTML (and therefore the previous build's JS) after an
// update. That leaves bugs fixed in the content still visible only in the
// viewer, while a normal browser revalidates the website. The parameter is
// ignored by the page and is removed from the URL by its first
// history.replaceState call.
func addContentVersion(pageURL, version string) string {
	if version == "" {
		return pageURL
	}
	u, err := url.Parse(pageURL)
	if err != nil {
		return pageURL
	}
	q := u.Query()
	q.Set("v", version)
	u.RawQuery = q.Encode()
	return u.String()
}

// resolveAddr reports the loopback address the viewer would listen on.
func resolveAddr(port int) string {
	l := listenLoopback(port)
	defer l.Close()
	return l.Addr().String()
}

// listenLoopback listens on 127.0.0.1:port, or on a random free port when
// port is 0 or already in use.
func listenLoopback(port int) net.Listener {
	if port >= 1 && port <= 65535 {
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			return l
		}
		log.Printf("Warning: port %d unavailable (%v), falling back to random port", port, err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("Cannot find free port: %v", err)
	}
	return l
}

type statusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(code int) {
	// net/http honours the first WriteHeader; record exactly that so the
	// access log shows the code the client actually saw.
	if !w.wroteHeader {
		w.status = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

// newMux builds the viewer HTTP routes. Every /api route is gated by
// requireAPIToken. /print/view is registered outside /api on purpose: the
// "Open in browser" print action hands that URL to the system browser, and it
// must keep working there (its ids are unguessable random handles).
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/history/add", historyAddHandler)
	mux.HandleFunc("/api/history/list", historyListHandler)
	mux.HandleFunc("/api/history/page", historyPageHandler)
	mux.HandleFunc("/api/favorites/add", favoritesAddHandler)
	mux.HandleFunc("/api/favorites/list", favoritesListHandler)
	mux.HandleFunc("/api/favorites/page", favoritesPageHandler)
	mux.HandleFunc("/api/open/external", openExternalHandler)
	mux.HandleFunc("/api/print/store", printStoreHandler)
	mux.HandleFunc("/api/dev/log", devLogHandler)
	mux.HandleFunc("/api/dev/page", devPageHandler)
	mux.HandleFunc("/api/options/page", optionsPageHandler)
	mux.HandleFunc("/api/options", optionsHandler)
	mux.HandleFunc("/api/version", versionHandler)
	mux.HandleFunc("/print/view", printViewHandler)
	mux.HandleFunc("/metrics", metricsHandler)
	mux.Handle("/csv/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		full, ok := projectFilePath(r.URL.Path)
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		http.ServeFile(w, r, full)
	}))
	mux.Handle("/gedcom/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		full, ok := projectFilePath(r.URL.Path)
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		http.ServeFile(w, r, full)
	}))
	mux.Handle("/", metricsMiddleware(logMiddleware(cacheControlMiddleware(http.FileServer(projectFS{})))))
	return mux
}

// requireAPIToken refuses every /api request that did not come from the
// viewer webview. The injected viewer chrome supplies the rotating header
// token for requests JavaScript can annotate; plain document navigations,
// which cannot set headers, are authenticated by the viewer-origin
// condition in checkToken instead. Regular pages (and /metrics, which
// must stay reachable from outside for monitoring) are not gated, so a
// copied content URL still opens in another browser.
func requireAPIToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			if !checkToken(r) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// cacheControlMiddleware marks page assets as revalidatable on every use.
// The viewer ships new content with each release; without an explicit cache
// directive a webview may keep running a stale index.html / ht_*.js from its
// previous run (a normal browser accessing the website always revalidates),
// which makes a fixed bug appear only in the viewer. Images, fonts and audio
// keep the default caching because their file names change when they change.
func cacheControlMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ext := strings.ToLower(path.Ext(r.URL.Path))
		// http.FileServer serves index.html for the root and redirects
		// /index.html there, so treat "/" as an HTML response.
		if r.URL.Path == "/" {
			ext = ".html"
		}
		switch ext {
		case ".html", ".js", ".css", ".json", ".md", ".xml", ".txt":
			w.Header().Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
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
