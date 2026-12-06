package metrics

import (
	"strings"
	"testing"
)

func TestExpositionGolden(t *testing.T) {
	r := New()
	c := r.Counter("clawhammer_http_requests_total", "HTTP requests.")
	c.Inc("group", "api", "code", "200")
	c.Add(2, "group", "api", "code", "200")
	c.Inc("group", "git", "code", "500")
	h := r.Histogram("clawhammer_http_request_duration_seconds", "Latency.", []float64{.1, 1})
	h.Observe(.05, "group", "api")
	h.Observe(.5, "group", "api")
	h.Observe(3, "group", "api")
	r.Collect(func(s *Scrape) { s.Gauge("clawhammer_queue_depth", "Queued Jobs.", 4) })
	var b strings.Builder
	if err := r.Write(&b); err != nil {
		t.Fatal(err)
	}
	want := `# HELP clawhammer_http_request_duration_seconds Latency.
# TYPE clawhammer_http_request_duration_seconds histogram
clawhammer_http_request_duration_seconds_bucket{group="api",le="0.1"} 1
clawhammer_http_request_duration_seconds_bucket{group="api",le="1"} 2
clawhammer_http_request_duration_seconds_bucket{group="api",le="+Inf"} 3
clawhammer_http_request_duration_seconds_sum{group="api"} 3.55
clawhammer_http_request_duration_seconds_count{group="api"} 3
# HELP clawhammer_http_requests_total HTTP requests.
# TYPE clawhammer_http_requests_total counter
clawhammer_http_requests_total{group="api",code="200"} 3
clawhammer_http_requests_total{group="git",code="500"} 1
# HELP clawhammer_queue_depth Queued Jobs.
# TYPE clawhammer_queue_depth gauge
clawhammer_queue_depth 4
`
	if b.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestLabelEscaping(t *testing.T) {
	r := New()
	r.Gauge("g", "h").Set(1, "k", "a\"b\\c\nd")
	var b strings.Builder
	_ = r.Write(&b)
	if !strings.Contains(b.String(), `g{k="a\"b\\c\nd"} 1`) {
		t.Fatal(b.String())
	}
}
