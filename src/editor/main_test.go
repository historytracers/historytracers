// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSStringEscapesScriptBreakout(t *testing.T) {
	for _, in := range []string{
		`</script><script>alert(1)</script>`,
		`"><img src=x onerror=alert(1)>`,
		"x\x00y",
		"line1\nline2",
	} {
		got := jsString(in)
		if strings.Contains(got, "</script>") {
			t.Fatalf("jsString(%q) allows </script> breakout: %s", in, got)
		}
		if !strings.HasPrefix(got, `"`) || !strings.HasSuffix(got, `"`) {
			t.Fatalf("jsString(%q) not a quoted literal: %s", in, got)
		}
	}
	if jsString("plain") != `"plain"` {
		t.Fatalf("unexpected jsString output: %s", jsString("plain"))
	}
}

func TestSanitizeLabelPath(t *testing.T) {
	for _, bad := range []string{"a<b", `a"b`, "a'b", "a`b", "a\nb", "a\rb", "a\x00b", strings.Repeat("a", 2048)} {
		if sanitizeLabelPath(bad) != "" {
			t.Fatalf("sanitizeLabelPath accepted %q", bad)
		}
	}
	if sanitizeLabelPath("/etc/historytracers/cert.pem") == "" {
		t.Fatal("sanitizeLabelPath rejected a legitimate path")
	}
}

func TestIsValidIndexName(t *testing.T) {
	for _, bad := range []string{"", ".", "..", ".hidden", "../evil", "/abs", "a/b", `a\b`, "a..b", `x"y`, "x'y", strings.Repeat("a", 200)} {
		if isValidIndexName(bad) {
			t.Fatalf("isValidIndexName accepted %q", bad)
		}
	}
	for _, good := range []string{"index", "atlas", "first_steps", "my-class2", "A1_-b"} {
		if !isValidIndexName(good) {
			t.Fatalf("isValidIndexName rejected %q", good)
		}
	}
}

func TestNormalizeSmartphonePrefixRejectsEscape(t *testing.T) {
	for _, bad := range []string{"../x", "..", "/abs/path", "a<>b", "a\nb", `a"b`} {
		if normalizeSmartphonePrefix(bad) != "" {
			t.Fatalf("normalizeSmartphonePrefix accepted %q", bad)
		}
	}
	if normalizeSmartphonePrefix("MYSMARTPHONE") != "MYSMARTPHONE" {
		t.Fatal("normalizeSmartphonePrefix rejected a legitimate prefix")
	}
}

func TestNormalizeImagesPathRejectsTraversal(t *testing.T) {
	for _, bad := range []string{"a/../b", "<img>", "a\nb"} {
		if normalizeImagesPath(bad) != "" {
			t.Fatalf("normalizeImagesPath accepted %q", bad)
		}
	}
}

func TestValidateEditPathContainment(t *testing.T) {
	old := rootDir
	rootDir = t.TempDir()
	defer func() { rootDir = old }()
	for _, bad := range []string{"../../etc/passwd", "lang/../../x.json", "/etc/passwd", ".."} {
		if _, err := validateEditPath(bad); err == nil {
			t.Fatalf("validateEditPath accepted %q", bad)
		}
	}
}

func TestSanitizeMetricsLabel(t *testing.T) {
	out := sanitizeMetricsLabel("x\"},evil{#\nnew\x00line")
	if strings.Contains(out, "\n") || strings.Contains(out, "\x00") {
		t.Fatalf("sanitizeMetricsLabel left control chars: %q", out)
	}
	if !strings.Contains(out, `\"`) {
		t.Fatalf("sanitizeMetricsLabel did not escape quote: %q", out)
	}
}

func TestEscapeHTMLText(t *testing.T) {
	got := escapeHTMLText(`</a><img src=x onerror=alert(1)>`)
	if strings.Contains(got, "<img") || strings.Contains(got, "</a>") {
		t.Fatalf("escapeHTMLText failed: %s", got)
	}
}

// resetMetricsForTest clears the global metrics state.
func resetMetricsForTest() {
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

func TestMetricsAddResetsAtMaximum(t *testing.T) {
	cases := []struct{ v, d, want int64 }{
		{0, 1, 1},
		{41, 1, 42},
		{metricsMax - 1, 1, metricsMax},
		{metricsMax, 1, 0},
		{metricsMax - 5, 10, 0},
		{metricsMax, 0, 0},
		{7, -3, 7},
	}
	for _, c := range cases {
		if got := metricsAdd(c.v, c.d); got != c.want {
			t.Errorf("metricsAdd(%d, %d) = %d, want %d", c.v, c.d, got, c.want)
		}
	}
}

func TestMetricsEndpointResetsCountersAtMaximum(t *testing.T) {
	resetMetricsForTest()
	defer resetMetricsForTest()

	handler := metricsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			metricsHandler(w, r)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("missing"))
	}))

	// Drive every counter to its maximum value.
	metricsMu.Lock()
	metricsCounts["GET:4xx"] = metricsMax
	metricsErrors["GET:4xx"] = metricsMax
	metricsDurationCounts["GET:4xx:0"] = metricsMax
	metricsPathCounts["/missing"] = metricsMax
	metricsReqBytesTotal = metricsMax
	metricsResBytesTotal = metricsMax
	metricsDurationSumNs = metricsMax
	metricsMu.Unlock()

	// One more request must reset the counters to zero instead of
	// overflowing to a negative value.
	req := httptest.NewRequest("GET", "/missing", strings.NewReader("x"))
	handler.ServeHTTP(httptest.NewRecorder(), req)

	metricsMu.Lock()
	got := map[string]int64{
		"counts":    metricsCounts["GET:4xx"],
		"errors":    metricsErrors["GET:4xx"],
		"path":      metricsPathCounts["/missing"],
		"req_bytes": metricsReqBytesTotal,
		"res_bytes": metricsResBytesTotal,
	}
	durSum := metricsDurationSumNs
	var bucketSum int64
	for _, v := range metricsDurationCounts {
		bucketSum = metricsAdd(bucketSum, v)
	}
	metricsMu.Unlock()
	for name, v := range got {
		if v != 0 {
			t.Errorf("%s = %d after reaching the maximum, want 0", name, v)
		}
	}
	if durSum < 0 || durSum == metricsMax {
		t.Errorf("duration sum = %d, want reset", durSum)
	}
	if bucketSum < 0 {
		t.Errorf("duration buckets went negative: %d", bucketSum)
	}

	// The /metrics endpoint must expose the reset values and never a
	// negative number.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/metrics status %d", rec.Code)
	}
	body := rec.Body.String()
	for _, line := range strings.Split(body, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if v := fields[len(fields)-1]; strings.HasPrefix(v, "-") {
			t.Errorf("negative metric value: %s", line)
		}
	}
	for _, want := range []string{
		`historytracers_http_errors_total{method="GET",status_class="4xx",my_name="empty"} 0`,
		`historytracers_http_request_size_bytes{my_name="empty"} 0`,
		`historytracers_http_response_size_bytes{my_name="empty"} 0`,
		`historytracers_http_requests_by_path{path="/missing",my_name="empty"} 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics missing %q\n%s", want, body)
		}
	}
}
