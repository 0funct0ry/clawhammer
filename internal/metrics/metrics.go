// Package metrics is a hand-written Prometheus text-format exporter (SPEC §20.2, no client_golang): counters,
// gauges and histograms with labels, plus scrape-time collectors, written in a deterministic order.
package metrics

import (
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Registry holds metric families and scrape-time collectors.
type Registry struct {
	mu         sync.Mutex
	fams       map[string]*family
	collectors []func(*Scrape)
}

type family struct {
	name, help, kind string
	buckets          []float64
	series           map[string]*series
}

type series struct {
	labels  []string // alternating key, value
	value   float64
	counts  []uint64 // histogram buckets (cumulative at write time)
	sum     float64
	observe uint64
}

// New returns an empty Registry.
func New() *Registry { return &Registry{fams: map[string]*family{}} }

// DefBuckets are the default latency buckets in seconds.
var DefBuckets = []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}

func (r *Registry) fam(name, help, kind string, buckets []float64) *family {
	r.mu.Lock()
	defer r.mu.Unlock()
	f := r.fams[name]
	if f == nil {
		f = &family{name: name, help: help, kind: kind, buckets: buckets, series: map[string]*series{}}
		r.fams[name] = f
	}
	return f
}

func (f *family) get(labels []string) *series {
	k := strings.Join(labels, "\xff")
	s := f.series[k]
	if s == nil {
		s = &series{labels: append([]string(nil), labels...)}
		if f.kind == "histogram" {
			s.counts = make([]uint64, len(f.buckets))
		}
		f.series[k] = s
	}
	return s
}

// Counter is a monotonically increasing family; labels are alternating key, value pairs.
type Counter struct {
	r *Registry
	f *family
}

// Counter registers (or returns) a counter family.
func (r *Registry) Counter(name, help string) *Counter {
	return &Counter{r, r.fam(name, help, "counter", nil)}
}

// Add increases the series identified by labels by v.
func (c *Counter) Add(v float64, labels ...string) {
	c.r.mu.Lock()
	c.f.get(labels).value += v
	c.r.mu.Unlock()
}

// Inc adds one.
func (c *Counter) Inc(labels ...string) { c.Add(1, labels...) }

// Gauge is a settable family.
type Gauge struct {
	r *Registry
	f *family
}

// Gauge registers (or returns) a gauge family.
func (r *Registry) Gauge(name, help string) *Gauge { return &Gauge{r, r.fam(name, help, "gauge", nil)} }

// Add changes the series by v (negative to decrease).
func (g *Gauge) Add(v float64, labels ...string) {
	g.r.mu.Lock()
	g.f.get(labels).value += v
	g.r.mu.Unlock()
}

// Set replaces the series value.
func (g *Gauge) Set(v float64, labels ...string) {
	g.r.mu.Lock()
	g.f.get(labels).value = v
	g.r.mu.Unlock()
}

// Histogram is a bucketed family.
type Histogram struct {
	r *Registry
	f *family
}

// Histogram registers (or returns) a histogram family; nil buckets use DefBuckets.
func (r *Registry) Histogram(name, help string, buckets []float64) *Histogram {
	if buckets == nil {
		buckets = DefBuckets
	}
	return &Histogram{r, r.fam(name, help, "histogram", buckets)}
}

// Observe records v in the series identified by labels.
func (h *Histogram) Observe(v float64, labels ...string) {
	h.r.mu.Lock()
	s := h.f.get(labels)
	for i, b := range h.f.buckets {
		if v <= b {
			s.counts[i]++
			break
		}
	}
	s.sum += v
	s.observe++
	h.r.mu.Unlock()
}

// Scrape lets a collector emit gauge/counter samples computed at scrape time.
type Scrape struct{ fams map[string]*family }

// Gauge emits one gauge sample.
func (s *Scrape) Gauge(name, help string, v float64, labels ...string) {
	s.sample(name, help, "gauge", v, labels)
}

// Counter emits one counter sample.
func (s *Scrape) Counter(name, help string, v float64, labels ...string) {
	s.sample(name, help, "counter", v, labels)
}

func (s *Scrape) sample(name, help, kind string, v float64, labels []string) {
	f := s.fams[name]
	if f == nil {
		f = &family{name: name, help: help, kind: kind, series: map[string]*series{}}
		s.fams[name] = f
	}
	f.get(labels).value = v
}

// Collect registers a function run at every scrape.
func (r *Registry) Collect(fn func(*Scrape)) {
	r.mu.Lock()
	r.collectors = append(r.collectors, fn)
	r.mu.Unlock()
}

// Write renders the exposition: families sorted by name, series sorted by labels.
func (r *Registry) Write(w io.Writer) error {
	r.mu.Lock()
	cols := append([]func(*Scrape){}, r.collectors...)
	r.mu.Unlock()
	sc := &Scrape{fams: map[string]*family{}}
	for _, c := range cols {
		c(sc)
	}
	r.mu.Lock()
	all := map[string]*family{}
	for k, v := range r.fams {
		all[k] = v
	}
	for k, v := range sc.fams {
		all[k] = v
	}
	names := make([]string, 0, len(all))
	for n := range all {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	for _, n := range names {
		f := all[n]
		if len(f.series) == 0 {
			continue
		}
		fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s %s\n", f.name, escapeHelp(f.help), f.name, f.kind)
		keys := make([]string, 0, len(f.series))
		for k := range f.series {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			s := f.series[k]
			if f.kind != "histogram" {
				fmt.Fprintf(&b, "%s%s %s\n", f.name, labelStr(s.labels), num(s.value))
				continue
			}
			var cum uint64
			for i, bound := range f.buckets {
				cum += s.counts[i]
				fmt.Fprintf(&b, "%s_bucket%s %d\n", f.name, labelStr(s.labels, "le", num(bound)), cum)
			}
			fmt.Fprintf(&b, "%s_bucket%s %d\n", f.name, labelStr(s.labels, "le", "+Inf"), s.observe)
			fmt.Fprintf(&b, "%s_sum%s %s\n%s_count%s %d\n", f.name, labelStr(s.labels), num(s.sum), f.name, labelStr(s.labels), s.observe)
		}
	}
	r.mu.Unlock()
	_, err := io.WriteString(w, b.String())
	return err
}

func labelStr(l []string, extra ...string) string {
	l = append(append([]string(nil), l...), extra...)
	if len(l) < 2 {
		return ""
	}
	parts := make([]string, 0, len(l)/2)
	for i := 0; i+1 < len(l); i += 2 {
		parts = append(parts, l[i]+`="`+escapeLabel(l[i+1])+`"`)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func escapeLabel(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, `"`, `\"`).Replace(s)
}

func escapeHelp(s string) string { return strings.NewReplacer(`\`, `\\`, "\n", `\n`).Replace(s) }

func num(v float64) string {
	switch {
	case math.IsInf(v, 1):
		return "+Inf"
	case math.IsInf(v, -1):
		return "-Inf"
	case math.IsNaN(v):
		return "NaN"
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}
