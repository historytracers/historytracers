// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBuildPageURL(t *testing.T) {
	tests := []struct {
		name     string
		addr     string
		class    string
		lang     string
		cal      string
		font     string
		want     string
		wantHost string
	}{
		{
			name: "no params",
			addr: "127.0.0.1:8080",
			want: "http://127.0.0.1:8080/index.html",
		},
		{
			name: "lang only",
			addr: "127.0.0.1:12345",
			lang: "pt-BR",
			want: "http://127.0.0.1:12345/index.html?lang=pt-BR",
		},
		{
			name:  "class only",
			addr:  "127.0.0.1:9999",
			class: "abc-123",
			want:  "http://127.0.0.1:9999/index.html?page=class_content&arg=abc-123",
		},
		{
			name:  "class and lang",
			addr:  "127.0.0.1:54321",
			class: "d290f1ee-6c54-4b01-90e6-d701748f0851",
			lang:  "es-ES",
			want:  "http://127.0.0.1:54321/index.html?page=class_content&arg=d290f1ee-6c54-4b01-90e6-d701748f0851&lang=es-ES",
		},
		{
			name:  "class with special chars",
			addr:  "127.0.0.1:7777",
			class: "a b/c",
			want:  "http://127.0.0.1:7777/index.html?page=class_content&arg=a+b%2Fc",
		},
		{
			name: "cal only",
			addr: "127.0.0.1:8080",
			cal:  "hebrew",
			want: "http://127.0.0.1:8080/index.html?cal=hebrew",
		},
		{
			name:  "class, lang, cal",
			addr:  "127.0.0.1:54321",
			class: "d290f1ee-6c54-4b01-90e6-d701748f0851",
			lang:  "es-ES",
			cal:   "julian",
			want:  "http://127.0.0.1:54321/index.html?page=class_content&arg=d290f1ee-6c54-4b01-90e6-d701748f0851&lang=es-ES&cal=julian",
		},
		{
			name: "font only",
			addr: "127.0.0.1:8080",
			font: "large",
			want: "http://127.0.0.1:8080/index.html?font=large",
		},
		{
			name:  "class, lang, cal, font",
			addr:  "127.0.0.1:54321",
			class: "d290f1ee-6c54-4b01-90e6-d701748f0851",
			lang:  "es-ES",
			cal:   "julian",
			font:  "small",
			want:  "http://127.0.0.1:54321/index.html?page=class_content&arg=d290f1ee-6c54-4b01-90e6-d701748f0851&lang=es-ES&cal=julian&font=small",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildPageURL(tt.addr, tt.class, tt.lang, tt.cal, tt.font)
			if got != tt.want {
				t.Errorf("buildPageURL() = %q, want %q", got, tt.want)
			}
			if !strings.HasPrefix(got, "http://"+tt.addr+"/") {
				t.Errorf("buildPageURL() host part mismatch: %q does not start with %q", got, "http://"+tt.addr+"/")
			}
		})
	}
}

func TestBuildPageURLEmptyAddr(t *testing.T) {
	got := buildPageURL("", "id", "", "", "")
	if !strings.HasPrefix(got, "http://") {
		t.Errorf("expected http prefix, got %q", got)
	}
	if !strings.Contains(got, "index.html") {
		t.Errorf("expected index.html in URL, got %q", got)
	}
}

func TestBuildPageURLOrder(t *testing.T) {
	got := buildPageURL("127.0.0.1:1", "myclass", "en", "", "")
	parts := strings.SplitN(got, "?", 2)
	if len(parts) != 2 {
		t.Fatalf("expected query string, got %q", got)
	}
	query := parts[1]
	params := strings.Split(query, "&")
	if len(params) < 2 {
		t.Fatalf("expected at least 2 params, got %d: %v", len(params), params)
	}
	if params[0] != "page=class_content" {
		t.Errorf("first param should be page=class_content, got %q", params[0])
	}
	if params[1] != "arg=myclass" {
		t.Errorf("second param should be arg=myclass, got %q", params[1])
	}
	if len(params) == 3 && params[2] != "lang=en" {
		t.Errorf("third param should be lang=en, got %q", params[2])
	}
}

func TestResolveAddrFixedPort(t *testing.T) {
	got := resolveAddr(8080)
	want := "127.0.0.1:8080"
	if got != want {
		t.Errorf("resolveAddr(8080) = %q, want %q", got, want)
	}
}

func TestResolveAddrPortZero(t *testing.T) {
	got := resolveAddr(0)
	if got == "" {
		t.Fatal("resolveAddr(0) returned empty string")
	}
	if !strings.HasPrefix(got, "127.0.0.1:") {
		t.Errorf("resolveAddr(0) = %q, want 127.0.0.1:<port>", got)
	}
	portStr := strings.TrimPrefix(got, "127.0.0.1:")
	if portStr == "" {
		t.Errorf("resolveAddr(0) missing port number: %q", got)
	}
}

func TestStatusWriter(t *testing.T) {
	w := httptest.NewRecorder()
	sw := &statusWriter{ResponseWriter: w, status: 0}
	if sw.status != 0 {
		t.Errorf("initial status = %d, want 0", sw.status)
	}
	sw.WriteHeader(http.StatusNotFound)
	if sw.status != http.StatusNotFound {
		t.Errorf("after WriteHeader(404) status = %d, want 404", sw.status)
	}
	// net/http honours the first WriteHeader call; the recorder must do
	// the same so the access log shows the code the client saw.
	sw.WriteHeader(http.StatusInternalServerError)
	if sw.status != http.StatusNotFound {
		t.Errorf("after WriteHeader(500) status = %d, want 404 (first wins)", sw.status)
	}
	if w.Code != http.StatusNotFound {
		t.Errorf("underlying recorder code = %d, want 404 (first wins)", w.Code)
	}
}

func TestLogMiddleware(t *testing.T) {
	var buf bytes.Buffer
	accessLog = log.New(&buf, "", 0)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	req := httptest.NewRequest("GET", "/test-path", nil)
	rec := httptest.NewRecorder()

	logMiddleware(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "ok" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "ok")
	}

	logLine := strings.TrimSpace(buf.String())
	if !strings.Contains(logLine, "GET") {
		t.Errorf("log missing GET: %q", logLine)
	}
	if !strings.Contains(logLine, "/test-path") {
		t.Errorf("log missing path: %q", logLine)
	}
	if !strings.Contains(logLine, "200") {
		t.Errorf("log missing status: %q", logLine)
	}
}

func TestBuildPageURLLangAlone(t *testing.T) {
	got := buildPageURL("127.0.0.1:9999", "", "es-ES", "", "")
	if !strings.HasSuffix(got, "lang=es-ES") {
		t.Errorf("expected lang param, got %q", got)
	}
}

func TestCacheControlMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	tests := []struct {
		path string
		want string
	}{
		{"/", "no-cache"},
		{"/index.html", "no-cache"},
		{"/js/ht_chart.js", "no-cache"},
		{"/css/ht_math.css", "no-cache"},
		{"/lang/en-US/abc.json", "no-cache"},
		{"/index.md", "no-cache"},
		{"/sitemap.xml", "no-cache"},
		{"/llms.txt", "no-cache"},
		{"/images/photo.jpg", ""},
		{"/audios/track.ogg", ""},
		{"/webfonts/fa-solid-900.woff2", ""},
	}
	for _, tt := range tests {
		req := httptest.NewRequest("GET", tt.path, nil)
		rec := httptest.NewRecorder()
		cacheControlMiddleware(handler).ServeHTTP(rec, req)
		if got := rec.Header().Get("Cache-Control"); got != tt.want {
			t.Errorf("%s: Cache-Control = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestCacheControlMiddlewareFileServerRoot(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(cacheControlMiddleware(http.FileServer(http.Dir(dir))))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/index.html")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if got, want := resp.Request.URL.Path, "/"; got != want {
		t.Fatalf("final request path = %q, want %q (redirect not followed)", got, want)
	}
	if got, want := resp.Header.Get("Cache-Control"), "no-cache"; got != want {
		t.Errorf("Cache-Control after redirect = %q, want %q", got, want)
	}
}

func TestAddContentVersion(t *testing.T) {
	tests := []struct {
		name    string
		pageURL string
		version string
		want    string
	}{
		{"no query", "http://127.0.0.1:1/index.html", "abc123", "http://127.0.0.1:1/index.html?v=abc123"},
		{"with query", "http://127.0.0.1:1/index.html?page=class_content", "abc123", "http://127.0.0.1:1/index.html?page=class_content&v=abc123"},
		{"with existing version", "http://127.0.0.1:1/index.html?v=old&page=class_content", "abc123", "http://127.0.0.1:1/index.html?page=class_content&v=abc123"},
		{"with fragment", "http://127.0.0.1:1/index.html#section", "abc123", "http://127.0.0.1:1/index.html?v=abc123#section"},
		{"with query and fragment", "http://127.0.0.1:1/index.html?page=class_content&lang=en#section", "abc123", "http://127.0.0.1:1/index.html?lang=en&page=class_content&v=abc123#section"},
		{"empty version keeps URL", "http://127.0.0.1:1/index.html", "", "http://127.0.0.1:1/index.html"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := addContentVersion(tt.pageURL, tt.version); got != tt.want {
				t.Errorf("addContentVersion(%q, %q) = %q, want %q", tt.pageURL, tt.version, got, tt.want)
			}
		})
	}
}

func TestContentVersionTracksIndex(t *testing.T) {
	dir := t.TempDir()
	index := filepath.Join(dir, "index.html")

	if got := contentVersion(dir); got != "" {
		t.Errorf("contentVersion(missing) = %q, want empty", got)
	}
	if got := contentVersion(""); got != "" {
		t.Errorf("contentVersion(\"\") = %q, want empty", got)
	}

	if err := os.WriteFile(index, []byte("build one"), 0644); err != nil {
		t.Fatal(err)
	}
	first := contentVersion(dir)
	if first == "" {
		t.Fatal("contentVersion returned empty for existing index.html")
	}
	if len(first) != 12 {
		t.Errorf("contentVersion length = %d, want 12", len(first))
	}

	if err := os.WriteFile(index, []byte("build two"), 0644); err != nil {
		t.Fatal(err)
	}
	second := contentVersion(dir)
	if second == first {
		t.Errorf("contentVersion did not change after index.html changed (%q)", first)
	}
}

func TestMetricsHandler(t *testing.T) {
	// The endpoint is opt-in; enable it for this test and restore afterwards.
	optionsMu.Lock()
	oldOptions := savedOptions
	savedOptions.MetricsDisabled = false
	savedOptions.MetricsDisabledSet = true
	optionsMu.Unlock()
	defer func() {
		optionsMu.Lock()
		savedOptions = oldOptions
		optionsMu.Unlock()
	}()

	// Record a few metric entries to populate counters
	metricsRecord("GET", "/index.html", 200, 50*time.Millisecond, 0, 2048)
	metricsRecord("GET", "/index.html?page=main", 200, 30*time.Millisecond, 0, 1024)
	metricsRecord("POST", "/api/history/add", 204, 10*time.Millisecond, 256, 0)
	metricsRecord("GET", "/nonexistent", 404, 5*time.Millisecond, 0, 128)

	req := httptest.NewRequest("GET", "/metrics", nil)
	rec := httptest.NewRecorder()
	metricsHandler(rec, req)

	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	checks := []string{
		"historytracers_uptime_seconds",
		`historytracers_http_requests_total{method="GET",status_class="2xx"`,
		`historytracers_http_requests_total{method="POST",status_class="2xx"`,
		`historytracers_http_requests_total{method="GET",status_class="4xx"`,
		"historytracers_http_request_duration_seconds_bucket{le=",
		"historytracers_http_requests_in_flight",
		`historytracers_http_errors_total{method="GET",status_class="4xx"`,
		`historytracers_http_requests_by_path{path="/index.html"`,
		`historytracers_http_requests_by_path{path="/nonexistent"`,
		"historytracers_http_request_size_bytes",
		"historytracers_http_response_size_bytes",
		"historytracers_http_request_duration_seconds_sum",
	}
	for _, c := range checks {
		if !strings.Contains(body, c) {
			t.Errorf("expected metrics output to contain %q", c)
		}
	}

	// Verify counts — the output includes a my_name label
	if !strings.Contains(body, `status_class="2xx"`+`,my_name="empty"} 2`) {
		t.Errorf("expected 2 GET 2xx requests, got:\n%s", body)
	}
}

func init() {
	// Reset metrics between tests
	metricsMu.Lock()
	metricsCounts = map[string]int64{}
	metricsErrors = map[string]int64{}
	metricsDurationCounts = map[string]int64{}
	metricsPathCounts = map[string]int64{}
	metricsReqBytesTotal = 0
	metricsResBytesTotal = 0
	metricsDurationSumNs = 0
	metricsMu.Unlock()
}

func TestViewerWindowOpenOverride(t *testing.T) {
	js := addressBarJS
	if !strings.Contains(js, "isPrintWindow") {
		t.Errorf("expected isPrintWindow check in addressBarJS")
	}
	// Regression: window.open shim should handle print preview and normal tabs
	if !strings.Contains(js, "openTab") {
		t.Errorf("expected openTab in window.open override")
	}
	// Check that print preview handles _closed guard
	if !strings.Contains(js, "_closed") {
		t.Errorf("expected _closed guard in print preview")
	}
	// Print preview must offer saving the content as a PDF file.
	if !strings.Contains(js, "Save as PDF") {
		t.Errorf("expected Save as PDF button in print preview")
	}
	if !strings.Contains(js, "htSavePdf") {
		t.Errorf("expected htSavePdf binding usage in print preview")
	}
}

func TestPDFDefaultName(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{"History Tracers", "History Tracers.pdf"},
		{"  Title  ", "Title.pdf"},
		{"", "document.pdf"},
		{"a/b:c*d?e\"f<g>h|i", "a-b-c-d-e-f-g-h-i.pdf"},
		{"Already.PDF", "Already.PDF"},
		{"line\nbreak", "linebreak.pdf"},
	}
	for _, tt := range tests {
		if got := pdfDefaultName(tt.title); got != tt.want {
			t.Errorf("pdfDefaultName(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
	if got := pdfDefaultName(strings.Repeat("x", 200)); len(got) != 124 {
		t.Errorf("long title length = %d, want 124", len(got))
	}
}

func TestViewerPrintWindowNavigable(t *testing.T) {
	// Regression for viewer print: window.open('about:blank') may return shim without location
	data, err := os.ReadFile("../../src/js/ht_common.js")
	if err != nil {
		t.Fatalf("failed to read ht_common.js: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "typeof printWindow.location") {
		t.Errorf("expected location check for printWindow in ht_common.js")
	}
	if !strings.Contains(content, "printWindow.close()") {
		t.Errorf("expected close handling for non-navigable printWindow")
	}
	if !strings.Contains(content, "htBuildPrintDocument") {
		t.Errorf("expected htBuildPrintDocument usage")
	}
	// Ensure viewer print does not leave empty preview
	if !strings.Contains(content, "window.open('about:blank'") {
		t.Errorf("expected placeholder window.open for viewer print")
	}
}

func TestContentTitlePrefersJSONTitle(t *testing.T) {
	contentDir = "../../www"
	contentTitleCache = sync.Map{}
	defer func() {
		contentDir = ""
		contentTitleCache = sync.Map{}
	}()

	tests := []struct {
		name   string
		page   string
		arg    string
		lang   string
		stored string
		want   string
	}{
		{
			name:   "index page resolves title over project name",
			page:   "physics",
			stored: "History Tracers",
			want:   "Universe",
		},
		{
			name:   "class content resolves by arg",
			page:   "class_content",
			arg:    "acknowledgement",
			stored: "History Tracers",
			want:   "Acknowledgement",
		},
		{
			name:   "family tree resolves by arg uuid",
			page:   "tree",
			arg:    "33c83383-b9b5-43ec-987d-68f027f342b2",
			stored: "History Tracers",
			want:   "Humans",
		},
		{
			name:   "stale stored title is overridden by JSON title",
			page:   "online_games",
			stored: "Universe",
			want:   "Online Games",
		},
		{
			name:   "title field preferred over header field",
			page:   "families",
			stored: "History Tracers",
			want:   "Families",
		},
		{
			name:   "unresolvable page falls back to stored",
			page:   "license",
			stored: "History Tracers",
			want:   "History Tracers",
		},
		{
			name:   "unsafe key falls back to stored",
			page:   "class_content",
			arg:    "../evil",
			stored: "History Tracers",
			want:   "History Tracers",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := contentTitle(tt.page, tt.arg, tt.lang, tt.stored)
			if got != tt.want {
				t.Errorf("contentTitle(%q, %q, %q, %q) = %q, want %q", tt.page, tt.arg, tt.lang, tt.stored, got, tt.want)
			}
		})
	}
}

func TestViewerTabScrollRestore(t *testing.T) {
	js := addressBarJS
	if !strings.Contains(js, "htTabSaveScroll") {
		t.Errorf("expected htTabSaveScroll in addressBarJS")
	}
	if !strings.Contains(js, "htTabRestoreScroll") {
		t.Errorf("expected htTabRestoreScroll in addressBarJS")
	}
	// selTab must save the outgoing tab offset before hiding it...
	if !strings.Contains(js, "htTabSaveScroll(active)") {
		t.Errorf("expected selTab to save the active tab scroll offset")
	}
	// ...and restore the incoming tab offset after showing it.
	if !strings.Contains(js, "htTabRestoreScroll(idx)") {
		t.Errorf("expected selTab to restore the selected tab scroll offset")
	}
}

func TestViewerAltF4ClosesApp(t *testing.T) {
	js := addressBarJS
	if !strings.Contains(js, "__htIsQuitKey") || !strings.Contains(js, "__htQuitViewer") {
		t.Errorf("expected Alt+F4 handling in addressBarJS")
	}
	if !strings.Contains(js, "e.keyCode===115") {
		t.Errorf("expected F4 key code check in addressBarJS")
	}
	if !strings.Contains(js, "closeWindow()") {
		t.Errorf("expected Alt+F4 handler to end the viewer via closeWindow")
	}
	if !strings.Contains(welcomePage, "keyCode===115") {
		t.Errorf("expected Alt+F4 handling in welcomePage")
	}
}

func TestViewerCtrlQClosesApp(t *testing.T) {
	for name, js := range map[string]string{"addressBarJS": addressBarJS, "welcomePage": welcomePage} {
		if !strings.Contains(js, "e.ctrlKey&&!e.altKey&&!e.shiftKey&&!e.metaKey") {
			t.Errorf("expected Ctrl+Q modifier check in %s", name)
		}
		if !strings.Contains(js, "e.keyCode===81") {
			t.Errorf("expected Q key code check in %s", name)
		}
		if strings.Contains(js, "KeyQ") {
			t.Errorf("%s must not match the physical KeyQ position (Ctrl+A on AZERTY)", name)
		}
	}
}

func TestTokenRotationConcurrent(t *testing.T) {
	// The token is rotated from request handlers and read on every
	// authenticated request; concurrent access must not race (verified
	// with -race). Note: checkToken is NOT asserted here because a
	// concurrent rotation legitimately invalidates a just-read token.
	rotateToken()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				rotateToken()
				if tok := currentToken(); len(tok) != 64 {
					t.Errorf("token has length %d, want 64 hex chars", len(tok))
					return
				}
			}
		}()
	}
	wg.Wait()
	// Sequential sanity: the current token authenticates.
	r, _ := http.NewRequest("POST", "/api/history/add", nil)
	r.Header.Set("X-HT-Token", currentToken())
	if !checkToken(r) {
		t.Error("checkToken rejected the current token")
	}
	r.Header.Set("X-HT-Token", "wrong")
	if checkToken(r) {
		t.Error("checkToken accepted a wrong token")
	}
}

func TestCheckTokenAcceptsViewerOrigin(t *testing.T) {
	rotateToken()

	// No credentials at all: refused.
	r, _ := http.NewRequest("GET", "http://127.0.0.1:8080/api/version", nil)
	if checkToken(r) {
		t.Fatal("checkToken accepted a request without credentials")
	}

	// Rotating header token (used by webview JavaScript).
	r.Header.Set("X-HT-Token", currentToken())
	if !checkToken(r) {
		t.Fatal("checkToken rejected the current header token")
	}

	// Wrong header token without any origin headers: refused.
	r.Header.Set("X-HT-Token", "wrong")
	if checkToken(r) {
		t.Fatal("checkToken accepted a wrong token")
	}

	// Document navigation carrying the viewer's own origin: accepted.
	r, _ = http.NewRequest("GET", "http://127.0.0.1:8080/api/version", nil)
	r.Header.Set("Referer", "http://127.0.0.1:8080/index.html?page=history")
	if !checkToken(r) {
		t.Fatal("checkToken rejected a navigation from the viewer origin")
	}

	// Same-origin request carrying Origin instead of Referer: accepted.
	r, _ = http.NewRequest("POST", "http://127.0.0.1:8080/api/options", nil)
	r.Header.Set("Origin", "http://127.0.0.1:8080")
	if !checkToken(r) {
		t.Fatal("checkToken rejected a same-origin request with Origin")
	}

	// Another loopback port (same host, different origin): refused.
	r, _ = http.NewRequest("GET", "http://127.0.0.1:8080/api/version", nil)
	r.Header.Set("Referer", "http://127.0.0.1:9999/evil.html")
	if checkToken(r) {
		t.Fatal("checkToken accepted a Referer from another loopback port")
	}

	// A remote origin whose host matches the request target (DNS rebinding)
	// is not loopback: refused.
	r, _ = http.NewRequest("GET", "http://attacker.example:8080/api/version", nil)
	r.Header.Set("Referer", "http://attacker.example:8080/")
	if checkToken(r) {
		t.Fatal("checkToken accepted a non-loopback host with a matching Referer")
	}

	// Typed URL in an external browser (no Origin, no Referer): refused.
	r, _ = http.NewRequest("GET", "http://127.0.0.1:8080/api/version", nil)
	if checkToken(r) {
		t.Fatal("checkToken accepted a request without any origin headers")
	}
}

func TestRequireAPIToken(t *testing.T) {
	rotateToken()
	oldLog := accessLog
	accessLog = log.New(io.Discard, "", 0)
	defer func() { accessLog = oldLog }()
	h := requireAPIToken(newMux())

	apiPaths := []string{
		"/api/version",
		"/api/options",
		"/api/history/list",
		"/api/history/page",
		"/api/favorites/list",
		"/api/favorites/page",
		"/api/dev/log",
		"/api/dev/page",
		"/api/options/page",
		"/api/print/store",
	}
	for _, p := range apiPaths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s without credentials: status=%d, want 403", p, rec.Code)
		}
	}

	// A document navigation inside the webview is authenticated by the
	// viewer origin it is initiated from.
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/version", nil)
	req.Header.Set("Referer", "http://127.0.0.1/index.html")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/version with viewer Referer: status=%d, want 200", rec.Code)
	}

	// The same navigation from another loopback port is refused.
	req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/version", nil)
	req.Header.Set("Referer", "http://127.0.0.1:9999/evil.html")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("/api/version with foreign-port Referer: status=%d, want 403", rec.Code)
	}

	// The header authenticates JavaScript requests.
	req = httptest.NewRequest(http.MethodGet, "/api/version", nil)
	req.Header.Set("X-HT-Token", currentToken())
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/version with header token: status=%d, want 200", rec.Code)
	}

	// Regular pages stay reachable so copied URLs open in other browsers.
	req = httptest.NewRequest(http.MethodGet, "/index.html", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusForbidden {
		t.Fatal("/index.html must not require viewer credentials")
	}

	// /metrics is not gated by the /api auth (it has its own settings
	// toggle). Force it enabled here and restore the previous state.
	optionsMu.Lock()
	oldSavedOptions := savedOptions
	savedOptions.MetricsDisabled = false
	savedOptions.MetricsDisabledSet = true
	optionsMu.Unlock()
	defer func() {
		optionsMu.Lock()
		savedOptions = oldSavedOptions
		optionsMu.Unlock()
	}()
	req = httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/metrics without credentials: status=%d, want 200", rec.Code)
	}

	// The print preview is intentionally outside /api (opened externally).
	req = httptest.NewRequest(http.MethodGet, "/print/view?id=", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusForbidden {
		t.Fatal("/print/view must not require viewer credentials")
	}
}

func TestPrintStoreReturnsNonAPIViewPath(t *testing.T) {
	rotateToken()
	req := httptest.NewRequest(http.MethodPost, "/api/print/store", strings.NewReader("<html><body>test</body></html>"))
	req.Header.Set("X-HT-Token", currentToken())
	rec := httptest.NewRecorder()
	printStoreHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("print store failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.HasPrefix(body, "/print/view?id=") {
		t.Fatalf("print store returned %q, want a /print/view?id= path", body)
	}
	if strings.Contains(body, "/api/") {
		t.Fatalf("print store must not return an /api path: %q", body)
	}

	// The moved route resolves without viewer credentials (it is opened in
	// the system browser on purpose) but still serves the stored document.
	id := strings.TrimPrefix(body, "/print/view?id=")
	req = httptest.NewRequest(http.MethodGet, "/print/view?id="+id, nil)
	rec = httptest.NewRecorder()
	requireAPIToken(newMux()).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/print/view: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "test") {
		t.Fatalf("/print/view did not serve the stored document: %q", rec.Body.String())
	}
}

func TestAddressBarOmitsViewerCookie(t *testing.T) {
	if strings.Contains(addressBarJS, "document.cookie='__ht_viewer_'") {
		t.Error("the viewer bootstrap must not set the __ht_viewer_ cookie")
	}
	if strings.Contains(addressBarJS, "__ht_cookie") {
		t.Error("the viewer bootstrap must not reference the cookie secret")
	}
	if strings.Contains(addressBarJS, "'/api/print/view'") {
		t.Error("print preview must be opened through /print/view, not /api/print/view")
	}
}

func TestParseInt64Strict(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"42", 42},
		{"  42  ", 42},
		{"-5", -5},
		{"", 0},
		{"12abc", 0},
		{"abc", 0},
		{"0x10", 0},
	}
	for _, c := range cases {
		if got := parseInt64(c.in); got != c.want {
			t.Errorf("parseInt64(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestWriteHistoryLockedRoundTrip(t *testing.T) {
	dir := t.TempDir()
	old := historyFile
	historyFile = dir + "/history.csv"
	defer func() { historyFile = old }()

	entries := []historyEntry{
		{Page: "main", ArgUUID: "a", People: "p", Time: 123, Title: "T", Lang: "en-US", Cal: "gregory"},
	}
	if err := writeHistoryLocked(entries); err != nil {
		t.Fatalf("writeHistoryLocked failed: %v", err)
	}
	got := readHistoryLocked()
	if len(got) != 1 || got[0].Title != "T" || got[0].Time != 123 {
		t.Fatalf("round trip mismatch: %+v", got)
	}
}

func TestWriteHistoryLockedError(t *testing.T) {
	old := historyFile
	historyFile = "/nonexistent-dir-ht/history.csv"
	defer func() { historyFile = old }()
	if err := writeHistoryLocked([]historyEntry{{Page: "main"}}); err == nil {
		t.Fatal("expected error writing to an invalid path")
	}
	if err := writeFavoritesLocked([]historyEntry{{Page: "main"}}); err == nil {
		t.Fatal("expected error writing favorites to an invalid path")
	}
}

func TestMetricsPathCardinalityCap(t *testing.T) {
	// Snapshot and restore the shared counters so this test cannot
	// disturb count-sensitive tests.
	metricsMu.Lock()
	saved := metricsPathCounts
	metricsPathCounts = map[string]int64{}
	metricsMu.Unlock()
	defer func() {
		metricsMu.Lock()
		metricsPathCounts = saved
		metricsMu.Unlock()
	}()

	for i := 0; i < 600; i++ {
		metricsRecord("GET", "/probe-"+strings.Repeat("x", 10)+"-"+string(rune('a'+i%26))+strings.Repeat("y", i%50), 200, time.Millisecond, 0, 0)
	}
	metricsMu.Lock()
	n := len(metricsPathCounts)
	_, overflow := metricsPathCounts["/other"]
	metricsMu.Unlock()
	if n > 513 {
		t.Fatalf("metricsPathCounts grew to %d entries, want at most 513", n)
	}
	if !overflow {
		t.Fatal("expected overflow bucket /other to be used")
	}
}

func TestMetricsNegativeSizesClamped(t *testing.T) {
	metricsMu.Lock()
	beforeReq := metricsReqBytesTotal
	beforeRes := metricsResBytesTotal
	metricsMu.Unlock()
	metricsRecord("GET", "/clamp-test", 200, time.Millisecond, -1, -1)
	metricsMu.Lock()
	dReq := metricsReqBytesTotal - beforeReq
	dRes := metricsResBytesTotal - beforeRes
	delete(metricsPathCounts, "/clamp-test")
	metricsMu.Unlock()
	if dReq != 0 || dRes != 0 {
		t.Fatalf("negative sizes changed counters by req=%d res=%d, want 0,0", dReq, dRes)
	}
}

func TestMetricsEndpointToggle(t *testing.T) {
	optionsMu.Lock()
	old := savedOptions
	// Unset (fresh/legacy options) hides the endpoint by default.
	savedOptions = optionsData{}
	optionsMu.Unlock()
	defer func() {
		optionsMu.Lock()
		savedOptions = old
		optionsMu.Unlock()
	}()

	// Disabled by default: the endpoint is not exposed.
	rec := httptest.NewRecorder()
	metricsHandler(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("metrics disabled by default: status=%d, want 404", rec.Code)
	}

	// Explicitly enabled in the settings page: monitoring clients can read it.
	optionsMu.Lock()
	savedOptions.MetricsDisabled = false
	savedOptions.MetricsDisabledSet = true
	optionsMu.Unlock()
	rec = httptest.NewRecorder()
	metricsHandler(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("metrics enabled: status=%d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "# HELP") {
		t.Fatal("metrics enabled: expected Prometheus output")
	}
}

func TestOptionsHandlerMetricsDisabled(t *testing.T) {
	dir := t.TempDir()
	oldOptionsFile := optionsFile
	optionsFile = filepath.Join(dir, "options.gob")
	defer func() { optionsFile = oldOptionsFile }()

	rotateToken()
	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/options", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-HT-Token", currentToken())
		rec := httptest.NewRecorder()
		optionsHandler(rec, req)
		return rec
	}

	// A partial update on fresh options keeps the default (hidden).
	if rec := post("mtobj=3"); rec.Code != http.StatusNoContent {
		t.Fatalf("partial options update failed: status=%d", rec.Code)
	}
	data, err := readOptions()
	if err != nil {
		t.Fatalf("cannot read options: %v", err)
	}
	if !data.MetricsDisabled {
		t.Fatal("/metrics must be disabled by default")
	}

	// Unchecking the option enables the endpoint.
	if rec := post("metrics_disabled=0"); rec.Code != http.StatusNoContent {
		t.Fatalf("enabling metrics failed: status=%d", rec.Code)
	}
	data, _ = readOptions()
	if data.MetricsDisabled {
		t.Fatal("metrics_disabled=0 did not enable the endpoint")
	}

	// A partial update (lang only) must not re-disable it.
	if rec := post("lang=pt-BR"); rec.Code != http.StatusNoContent {
		t.Fatalf("partial options update failed: status=%d", rec.Code)
	}
	data, _ = readOptions()
	if data.MetricsDisabled {
		t.Fatal("partial update re-disabled /metrics")
	}

	// Checking the option hides it again.
	if rec := post("metrics_disabled=1"); rec.Code != http.StatusNoContent {
		t.Fatalf("disabling metrics failed: status=%d", rec.Code)
	}
	data, _ = readOptions()
	if !data.MetricsDisabled {
		t.Fatal("metrics_disabled=1 did not hide the endpoint")
	}
}

func TestOptionsPageRendersMetricsToggle(t *testing.T) {
	dir := t.TempDir()
	oldOptionsFile := optionsFile
	optionsFile = filepath.Join(dir, "options.gob")
	defer func() { optionsFile = oldOptionsFile }()

	// Zero-value options render with the toggle checked (default hidden).
	if err := writeOptionsLocked(optionsData{}); err != nil {
		t.Fatalf("cannot seed options: %v", err)
	}
	rec := httptest.NewRecorder()
	optionsPageHandler(rec, httptest.NewRequest(http.MethodGet, "/api/options/page", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("options page failed: status=%d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "id=\"opt_metrics_disabled\"") {
		t.Error("options page is missing the /metrics checkbox")
	}
	if !strings.Contains(body, "var metricsDisabledVal=true;") {
		t.Error("options page does not show /metrics disabled by default")
	}
	if !strings.Contains(body, "metrics_disabled='+md") {
		t.Error("options page does not submit metrics_disabled")
	}
	if !strings.Contains(body, "Disable the /metrics endpoint") {
		t.Error("options page is missing the localized /metrics label")
	}
}

func TestValidateOptionsMtObj(t *testing.T) {
	d := optionsData{MtObj: "19"}
	validateOptions(&d)
	if d.MtObj != "19" {
		t.Fatalf("valid mtobj %q was rejected", d.MtObj)
	}
	for _, invalid := range []string{"20", "99", "-1", "abc", "01"} {
		d = optionsData{MtObj: invalid}
		validateOptions(&d)
		if d.MtObj != "" {
			t.Fatalf("invalid mtobj %q was accepted", invalid)
		}
	}
}

func TestOptionsHandlerMtObjPartialUpdate(t *testing.T) {
	dir := t.TempDir()
	oldOptionsFile := optionsFile
	optionsFile = filepath.Join(dir, "options.gob")
	defer func() { optionsFile = oldOptionsFile }()

	if err := writeOptionsLocked(optionsData{Lang: "pt-BR", Cal: "gregory", MtObj: "1"}); err != nil {
		t.Fatalf("cannot seed options: %v", err)
	}
	rotateToken()

	req := httptest.NewRequest(http.MethodPost, "/api/options", strings.NewReader("mtobj=3"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-HT-Token", currentToken())
	rec := httptest.NewRecorder()
	optionsHandler(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("options POST failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	next := rec.Header().Get("X-HT-Next-Token")
	if next == "" {
		t.Fatal("expected a rotated token in X-HT-Next-Token")
	}
	data, err := readOptions()
	if err != nil {
		t.Fatalf("cannot read options: %v", err)
	}
	if data.MtObj != "3" {
		t.Fatalf("mtobj=%q, want 3", data.MtObj)
	}
	if data.Lang != "pt-BR" || data.Cal != "gregory" {
		t.Fatalf("partial update dropped other fields: %+v", data)
	}
	if savedOptions.MtObj != "3" {
		t.Fatalf("savedOptions not updated: %+v", savedOptions)
	}

	// Invalid values are ignored (the stored one survives).
	req = httptest.NewRequest(http.MethodPost, "/api/options", strings.NewReader("mtobj=banana"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-HT-Token", next)
	rec = httptest.NewRecorder()
	optionsHandler(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("options POST failed: status=%d", rec.Code)
	}
	data, _ = readOptions()
	if data.MtObj != "3" {
		t.Fatalf("invalid mtobj replaced the stored one: %q", data.MtObj)
	}

	// Requests without the current token are refused.
	req = httptest.NewRequest(http.MethodPost, "/api/options", strings.NewReader("mtobj=4"))
	rec = httptest.NewRecorder()
	optionsHandler(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for missing token, got %d", rec.Code)
	}
}

func TestOptionsHandlerFamilyTree(t *testing.T) {
	oldOptionsFile, oldOptions := optionsFile, savedOptions
	optionsFile = filepath.Join(t.TempDir(), "options.gob")
	defer func() { optionsFile, savedOptions = oldOptionsFile, oldOptions }()

	if err := writeOptionsLocked(optionsData{Lang: "pt-BR", MtObj: "1"}); err != nil {
		t.Fatalf("cannot seed options: %v", err)
	}
	rotateToken()
	// Invalid values and updates of other options keep the stored choice.
	for _, step := range []struct{ body, colors, dates, order string }{
		{"mtobj=2", "", "", ""}, {"tree_sex_colors=yes", "yes", "", ""}, {"tree_sex_colors=banana", "yes", "", ""},
		{"tree_dates=yes", "yes", "yes", ""}, {"tree_dates=banana", "yes", "yes", ""}, {"mtobj=1", "yes", "yes", ""},
		{"tree_order=men", "yes", "yes", "men"}, {"tree_order=banana", "yes", "yes", "men"}, {"tree_order=women", "yes", "yes", "women"},
		{"tree_sex_colors=no", "no", "yes", "women"}, {"tree_dates=no", "no", "no", "women"}, {"tree_dates=yes", "no", "yes", "women"},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/options", strings.NewReader(step.body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-HT-Token", currentToken())
		rec := httptest.NewRecorder()
		optionsHandler(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("%s: status=%d", step.body, rec.Code)
		}
		data, err := readOptions()
		if err != nil {
			t.Fatalf("cannot read options: %v", err)
		}
		if data.TreeSexColors != step.colors || data.TreeDates != step.dates || data.TreeOrder != step.order || data.Lang != "pt-BR" {
			t.Fatalf("%s: unexpected options %+v", step.body, data)
		}
	}
	rec := httptest.NewRecorder()
	optionsHandler(rec, httptest.NewRequest(http.MethodGet, "/api/options", nil))
	if body := rec.Body.String(); !strings.Contains(body, `"tree_sex_colors":"no"`) || !strings.Contains(body, `"tree_dates":"yes"`) || !strings.Contains(body, `"tree_order":"women"`) {
		t.Fatalf("GET does not return the choice: %s", rec.Body.String())
	}
}

// Tree links (Father/Mother in another family block) use target="_blank" with
// onclick="htLoadPage(...); return false;": the page navigates in place. The
// viewer's _blank handlers must skip clicks the page already cancelled, or the
// same page is also opened in a new tab, unlike Firefox/Chromium.
func TestViewerBlankLinkRespectsHandledClick(t *testing.T) {
	js := addressBarJS
	if n := strings.Count(js, "if(ie.defaultPrevented)return;"); n != 1 {
		t.Errorf("iframe click handler: found %d defaultPrevented checks, want 1", n)
	}
	if n := strings.Count(js, "if(e.defaultPrevented)return;"); n != 1 {
		t.Errorf("document click handler: found %d defaultPrevented checks, want 1", n)
	}
	for _, h := range []string{"if(ie.defaultPrevented)return;", "if(e.defaultPrevented)return;"} {
		i := strings.Index(js, h)
		j := strings.Index(js[i:], "openOrExternal(")
		if i < 0 || j < 0 {
			t.Errorf("expected %q before the openOrExternal call", h)
		}
	}
}

// The person selected in a tree page (person_id) must survive in the last page,
// so the viewer reopens on the same person; invalid values are dropped.
func TestHistoryAddKeepsPersonIDInLastPage(t *testing.T) {
	dir := t.TempDir()
	oldHistory, oldOptions, oldSaved := historyFile, optionsFile, savedOptions
	historyFile = filepath.Join(dir, "history.csv")
	optionsFile = filepath.Join(dir, "options.bin")
	defer func() { historyFile, optionsFile, savedOptions = oldHistory, oldOptions, oldSaved }()

	post := func(body string) string {
		t.Helper()
		rotateToken()
		req := httptest.NewRequest(http.MethodPost, "/api/history/add", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-HT-Token", currentToken())
		rec := httptest.NewRecorder()
		historyAddHandler(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("history add failed: status=%d body=%s", rec.Code, rec.Body.String())
		}
		data, err := readOptions()
		if err != nil {
			t.Fatalf("cannot read options: %v", err)
		}
		return data.LastPage
	}

	got := post("page=tree&arg=3c463a57-284b-4f4a-a52e-033124b389d0&person_id=0dff9a38-37d2-4af8-a692-9e8f499c872d&lang=en-US&cal=gregory")
	want := "/index.html?page=tree&arg=3c463a57-284b-4f4a-a52e-033124b389d0&person_id=0dff9a38-37d2-4af8-a692-9e8f499c872d&lang=en-US&cal=gregory"
	if got != want {
		t.Fatalf("LastPage=%q, want %q", got, want)
	}
	if !isValidHomeOrLastPage(got) {
		t.Fatalf("LastPage %q is not accepted on startup", got)
	}

	got = post("page=tree&arg=3c463a57-284b-4f4a-a52e-033124b389d0&person_id=%3Cscript%3E&lang=en-US")
	if strings.Contains(got, "person_id") {
		t.Fatalf("invalid person_id kept in LastPage: %q", got)
	}
}
