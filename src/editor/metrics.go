// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"math"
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
	metricsCounts = map[string]int64{}
	metricsErrors = map[string]int64{}

	metricsDurationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}
	metricsDurationCounts  = map[string]int64{}

	metricsPathCounts    = map[string]int64{}
	metricsReqBytesTotal int64
	metricsResBytesTotal int64
	metricsDurationSumNs int64
)

// metricsMax is the largest value a metrics counter can hold.
const metricsMax int64 = math.MaxInt64

// metricsAdd returns v+d, resetting the counter to zero when it has reached
// metricsMax or the addition would overflow, so a counter never wraps
// around to a negative value. Negative deltas are ignored.
func metricsAdd(v, d int64) int64 {
	if d < 0 {
		return v
	}
	if v < 0 || v >= metricsMax || d > metricsMax-v {
		return 0
	}
	return v + d
}

// metricsSum adds two already-stored counter values, saturating at metricsMax
// instead of resetting. Aggregating stored series this way is order-independent,
// so the exported total/bucket counts do not depend on map iteration order.
// Recording new samples still uses metricsAdd (which resets at the maximum).
func metricsSum(a, b int64) int64 {
	if b < 0 {
		return a
	}
	if a < 0 {
		return b
	}
	if a > metricsMax-b {
		return metricsMax
	}
	return a + b
}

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

func normaliseMetricPath(p string) string {
	if idx := strings.IndexByte(p, '?'); idx >= 0 {
		p = p[:idx]
	}
	parts := strings.Split(p, "/")
	for i, part := range parts {
		if len(part) == 36 && strings.Count(part, "-") == 4 {
			parts[i] = ":uuid"
		}
	}
	result := strings.Join(parts, "/")
	if result == "" {
		result = "/"
	}
	return result
}

type metricRecorder struct {
	http.ResponseWriter
	statusCode int
	method     string
	path       string
	start      time.Time
	reqSize    int64
	resSize    int64
}

func (r *metricRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *metricRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.resSize += int64(n)
	return n, err
}

func metricsRecord(method, path string, status int, dur time.Duration, reqSize, resSize int64) {
	sc := statusClass(status)
	key := method + ":" + sc
	bucketKey := key + ":" + strconv.Itoa(metricsDurationBucket(dur))
	normPath := normaliseMetricPath(path)
	// ContentLength is -1 when unknown (e.g. chunked encoding); never
	// let it drive the byte counters negative.
	if reqSize < 0 {
		reqSize = 0
	}
	if resSize < 0 {
		resSize = 0
	}

	durNs := dur.Nanoseconds()
	if durNs < 0 {
		durNs = 0
	}

	metricsMu.Lock()
	metricsCounts[key] = metricsAdd(metricsCounts[key], 1)
	if status >= 400 {
		metricsErrors[key] = metricsAdd(metricsErrors[key], 1)
	}
	metricsDurationCounts[bucketKey] = metricsAdd(metricsDurationCounts[bucketKey], 1)
	metricsPathCounts[normPath] = metricsAdd(metricsPathCounts[normPath], 1)
	metricsReqBytesTotal = metricsAdd(metricsReqBytesTotal, reqSize)
	metricsResBytesTotal = metricsAdd(metricsResBytesTotal, resSize)
	metricsDurationSumNs = metricsAdd(metricsDurationSumNs, durNs)
	metricsMu.Unlock()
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

func sortedKeys(m map[string]int64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	uptime := time.Since(metricsStartTime).Seconds()

	metricsMu.Lock()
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
		totalReq = metricsSum(totalReq, v)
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
	keys := sortedKeys(counts)
	for _, k := range keys {
		parts := strings.SplitN(k, ":", 2)
		method, sc := parts[0], parts[1]
		fmt.Fprintf(b, "%s{method=%q,status_class=%q,my_name=\"%s\"} %d\n", metricsReqTotal, method, sc, myName, counts[k])
	}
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
	fmt.Fprintf(b, "%s_bucket{le=%q,my_name=\"%s\"} %d\n", metricsReqDuration, "+Inf", myName, totalReq)
	for i := len(metricsDurationBuckets) - 1; i >= 0; i-- {
		var bucketTotal int64
		for dk, dv := range durCounts {
			parts := strings.SplitN(dk, ":", 3)
			bi, _ := strconv.Atoi(parts[2])
			if bi <= i {
				bucketTotal = metricsSum(bucketTotal, dv)
			}
		}
		fmt.Fprintf(b, "%s_bucket{le=%q,my_name=\"%s\"} %d\n", metricsReqDuration, fmt.Sprintf("%.3f", metricsDurationBuckets[i]), myName, bucketTotal)
	}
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

	fmt.Fprintln(b)
	fmt.Fprintln(b, "# HELP historytracers_http_requests_by_path Total requests by normalised path")
	fmt.Fprintln(b, "# TYPE historytracers_http_requests_by_path counter")
	pkeys := sortedKeys(pathCounts)
	for _, k := range pkeys {
		fmt.Fprintf(b, "historytracers_http_requests_by_path{path=%q,my_name=\"%s\"} %d\n", k, myName, pathCounts[k])
	}

	w.Write([]byte(b.String()))
}
