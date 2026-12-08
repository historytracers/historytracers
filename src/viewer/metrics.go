// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var metricsStartTime = time.Now()

const (
	metricsReqTotal    = "historytracers_http_requests_total"
	metricsReqDuration = "historytracers_http_request_duration_seconds"
	metricsReqInFlight = "historytracers_http_requests_in_flight"
	metricsErrorsTotal = "historytracers_http_errors_total"
	metricsUptime      = "historytracers_uptime_seconds"
	metricsReqBytes    = "historytracers_http_request_size_bytes"
	metricsResBytes    = "historytracers_http_response_size_bytes"
)

var (
	metricsActive int64

	metricsMu     sync.Mutex
	metricsCounts = map[string]int64{} // "method:statusClass" -> count
	metricsErrors = map[string]int64{} // "method:statusClass" -> count

	// Duration buckets in seconds (same defaults as Prometheus client_golang)
	metricsDurationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}
	// "method:statusClass:bucketIdx" -> count
	metricsDurationCounts = map[string]int64{}

	metricsPathCounts    = map[string]int64{} // "path" -> count for top-N reporting
	metricsReqBytesTotal int64
	metricsResBytesTotal int64
	metricsDurationSumNs int64
)

func statusClass(code int) string {
	switch {
	case code < 200:
		return "1xx"
	case code < 300:
		return "2xx"
	case code < 400:
		return "3xx"
	case code < 500:
		return "4xx"
	default:
		return "5xx"
	}
}

func metricsDurationBucket(d time.Duration) int {
	sec := d.Seconds()
	for i, b := range metricsDurationBuckets {
		if sec <= b {
			return i
		}
	}
	return len(metricsDurationBuckets)
}

func metricsRecord(method, path string, status int, dur time.Duration, reqSize, resSize int64) {
	sc := statusClass(status)
	key := method + ":" + sc
	bucketKey := key + ":" + strconv.Itoa(metricsDurationBucket(dur))

	// Normalise path for cardinality: strip UUIDs and numeric IDs
	normPath := normaliseMetricPath(path)

	// ContentLength is -1 when unknown (e.g. chunked encoding); never
	// let it drive the byte counters negative.
	if reqSize < 0 {
		reqSize = 0
	}
	if resSize < 0 {
		resSize = 0
	}

	metricsMu.Lock()
	metricsCounts[key]++
	if status >= 400 {
		metricsErrors[key]++
	}
	metricsDurationCounts[bucketKey]++
	// Cap path cardinality: arbitrary client paths would otherwise grow
	// this map without bound. Overflow buckets into "/other" so totals
	// stay exact.
	if _, ok := metricsPathCounts[normPath]; !ok && len(metricsPathCounts) >= 512 {
		normPath = "/other"
	}
	metricsPathCounts[normPath]++
	metricsReqBytesTotal += reqSize
	metricsResBytesTotal += resSize
	metricsDurationSumNs += dur.Nanoseconds()
	metricsMu.Unlock()
}

func normaliseMetricPath(p string) string {
	// Replace /index.html?page=class_content&arg=<uuid> -> /class_content
	if strings.Contains(p, "?") {
		parts := strings.SplitN(p, "?", 2)
		base := parts[0]
		if len(parts) > 1 {
			q := parts[1]
			if strings.HasPrefix(q, "page=") {
				pageVal := q
				if idx := strings.Index(q, "&"); idx >= 0 {
					pageVal = q[:idx]
				}
				if len(pageVal) > 5 {
					return "/" + pageVal[5:]
				}
			}
		}
		return base
	}
	return p
}

type metricRecorder struct {
	http.ResponseWriter
	statusCode int
	method     string
	path       string
	start      time.Time
	reqSize    int64
	resSize    int64
	// wroteHeader is set by the first WriteHeader call.
	wroteHeader bool
}

func (r *metricRecorder) WriteHeader(code int) {
	// net/http honours only the first WriteHeader; record that one (see
	// statusWriter) so the metrics show the status the client received.
	if !r.wroteHeader {
		r.statusCode = code
		r.wroteHeader = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *metricRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.resSize += int64(n)
	return n, err
}

func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt64(&metricsActive, 1)

		rec := &metricRecorder{
			ResponseWriter: w,
			statusCode:     200,
			method:         req.Method,
			path:           req.URL.RequestURI(),
			start:          time.Now(),
			reqSize:        req.ContentLength,
		}

		// Prevent /metrics from instrumenting itself
		if req.URL.Path == "/metrics" {
			next.ServeHTTP(w, req)
			atomic.AddInt64(&metricsActive, -1)
			return
		}

		next.ServeHTTP(rec, req)

		dur := time.Since(rec.start)
		metricsRecord(rec.method, rec.path, rec.statusCode, dur, rec.reqSize, rec.resSize)

		atomic.AddInt64(&metricsActive, -1)
	})
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	// /metrics is hidden by default; the options page can enable it. Reply 404
	// so a hidden endpoint is indistinguishable from an absent one.
	if metricsEndpointDisabled() {
		http.NotFound(w, r)
		return
	}
	uptime := time.Since(metricsStartTime).Seconds()

	metricsMu.Lock()
	// Snapshot counts
	counts := make(map[string]int64, len(metricsCounts))
	for k, v := range metricsCounts {
		counts[k] = v
	}
	errs := make(map[string]int64, len(metricsErrors))
	for k, v := range metricsErrors {
		errs[k] = v
	}
	durCounts := make(map[string]int64, len(metricsDurationCounts))
	for k, v := range metricsDurationCounts {
		durCounts[k] = v
	}
	pathCounts := make(map[string]int64, len(metricsPathCounts))
	for k, v := range metricsPathCounts {
		pathCounts[k] = v
	}
	snapshotReqBytes := metricsReqBytesTotal
	snapshotResBytes := metricsResBytesTotal
	snapshotDurationSumNs := metricsDurationSumNs
	metricsMu.Unlock()

	active := atomic.LoadInt64(&metricsActive)
	var totalReq int64
	for _, v := range counts {
		totalReq += v
	}

	optionsMu.Lock()
	myName := savedOptions.MyName
	optionsMu.Unlock()
	if myName == "" {
		myName = "empty"
	}
	myName = sanitizeMetricsLabel(myName)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")

	b := &strings.Builder{}

	fmt.Fprintln(b, "# HELP", metricsUptime, "Server uptime in seconds")
	fmt.Fprintln(b, "# TYPE", metricsUptime, "gauge")
	fmt.Fprintf(b, "%s{my_name=\"%s\"} %.0f\n", metricsUptime, myName, uptime)

	fmt.Fprintln(b)
	fmt.Fprintln(b, "# HELP", metricsReqInFlight, "Current number of in-flight HTTP requests")
	fmt.Fprintln(b, "# TYPE", metricsReqInFlight, "gauge")
	fmt.Fprintf(b, "%s{my_name=\"%s\"} %d\n", metricsReqInFlight, myName, active)

	fmt.Fprintln(b)
	fmt.Fprintln(b, "# HELP", metricsReqTotal, "Total HTTP requests by method and status class")
	fmt.Fprintln(b, "# TYPE", metricsReqTotal, "counter")
	// Sort for deterministic output
	keys := sortedKeys(counts)
	for _, k := range keys {
		parts := strings.SplitN(k, ":", 2)
		method, sc := parts[0], parts[1]
		fmt.Fprintf(b, "%s{method=%q,status_class=%q,my_name=\"%s\"} %d\n", metricsReqTotal, method, sc, myName, counts[k])
	}
	// Also total without labels
	fmt.Fprintf(b, "%s_total{my_name=\"%s\"} %d\n", metricsReqTotal, myName, totalReq)

	fmt.Fprintln(b)
	fmt.Fprintln(b, "# HELP", metricsErrorsTotal, "Total HTTP errors (4xx/5xx) by method and status class")
	fmt.Fprintln(b, "# TYPE", metricsErrorsTotal, "counter")
	ekeys := sortedKeys(errs)
	for _, k := range ekeys {
		parts := strings.SplitN(k, ":", 2)
		method, sc := parts[0], parts[1]
		fmt.Fprintf(b, "%s{method=%q,status_class=%q,my_name=\"%s\"} %d\n", metricsErrorsTotal, method, sc, myName, errs[k])
	}

	fmt.Fprintln(b)
	fmt.Fprintln(b, "# HELP", metricsReqDuration, "Request duration histogram buckets")
	fmt.Fprintln(b, "# TYPE", metricsReqDuration, "histogram")
	// Buckets go in increasing order of le, ending with +Inf, as the
	// exposition format expects.
	for i := range metricsDurationBuckets {
		var bucketTotal int64
		for dk, dv := range durCounts {
			parts := strings.SplitN(dk, ":", 3)
			bi, _ := strconv.Atoi(parts[2])
			if bi <= i {
				bucketTotal += dv
			}
		}
		fmt.Fprintf(b, "%s_bucket{le=%q,my_name=\"%s\"} %d\n", metricsReqDuration, fmt.Sprintf("%.3f", metricsDurationBuckets[i]), myName, bucketTotal)
	}
	fmt.Fprintf(b, "%s_bucket{le=%q,my_name=\"%s\"} %d\n", metricsReqDuration, "+Inf", myName, totalReq)
	fmt.Fprintf(b, "%s_count{my_name=\"%s\"} %d\n", metricsReqDuration, myName, totalReq)
	fmt.Fprintf(b, "%s_sum{my_name=\"%s\"} %.6f\n", metricsReqDuration, myName, float64(snapshotDurationSumNs)/1e9)

	fmt.Fprintln(b)
	fmt.Fprintln(b, "# HELP", metricsReqBytes, "Total HTTP request body bytes received")
	fmt.Fprintln(b, "# TYPE", metricsReqBytes, "counter")
	fmt.Fprintf(b, "%s{my_name=\"%s\"} %d\n", metricsReqBytes, myName, snapshotReqBytes)

	fmt.Fprintln(b)
	fmt.Fprintln(b, "# HELP", metricsResBytes, "Total HTTP response body bytes sent")
	fmt.Fprintln(b, "# TYPE", metricsResBytes, "counter")
	fmt.Fprintf(b, "%s{my_name=\"%s\"} %d\n", metricsResBytes, myName, snapshotResBytes)

	// Top paths by request count
	fmt.Fprintln(b)
	fmt.Fprintln(b, "# HELP historytracers_http_requests_by_path Total requests by normalised path")
	fmt.Fprintln(b, "# TYPE historytracers_http_requests_by_path counter")
	// Paths come from clients: escape them with the Prometheus rules (Go's
	// %q emits \u and \x escapes that the format does not have). Escaping
	// also caps the length, so merge paths that end up with the same label
	// instead of printing a duplicate series.
	labelCounts := make(map[string]int64, len(pathCounts))
	for k, v := range pathCounts {
		labelCounts[sanitizeMetricsLabel(k)] += v
	}
	for _, k := range sortedKeys(labelCounts) {
		fmt.Fprintf(b, "historytracers_http_requests_by_path{path=\"%s\",my_name=\"%s\"} %d\n", k, myName, labelCounts[k])
	}

	w.Write([]byte(b.String()))
}

func sortedKeys(m map[string]int64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
