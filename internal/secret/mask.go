package secret

import (
	"encoding/base64"
	"net/url"
	"sort"
	"strings"
	"sync"
)

// Replacement is what a masked value is replaced with.
const Replacement = "•••"

// Masker is a per-Job set of protected values; it implements logs.Masker through Hub.
type Masker struct {
	mu   sync.RWMutex
	jobs map[string]*matcher
}

// NewMasker returns an empty Masker.
func NewMasker() *Masker { return &Masker{jobs: map[string]*matcher{}} }

// Register protects values for jobID (values shorter than MinMaskedBytes are ignored).
func (m *Masker) Register(jobID string, values []string) {
	pats := Variants(values)
	if len(pats) == 0 {
		return
	}
	mt := newMatcher(pats)
	m.mu.Lock()
	m.jobs[jobID] = mt
	m.mu.Unlock()
}

// Unregister forgets a Job's values.
func (m *Masker) Unregister(jobID string) {
	m.mu.Lock()
	delete(m.jobs, jobID)
	m.mu.Unlock()
}

// Mask implements logs.Masker.
func (m *Masker) Mask(jobID, text string) string {
	m.mu.RLock()
	mt := m.jobs[jobID]
	m.mu.RUnlock()
	if mt == nil {
		return text
	}
	return mt.mask(text)
}

// Variants returns every protected form: raw, std/URL-safe base64 (padded and not),
// percent-encoded, and each line (>= MinMaskedBytes) of multi-line values.
func Variants(values []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if len(s) >= MinMaskedBytes && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, v := range values {
		if len(v) < MinMaskedBytes {
			continue
		}
		add(v)
		b := []byte(v)
		add(base64.StdEncoding.EncodeToString(b))
		add(base64.RawStdEncoding.EncodeToString(b))
		add(base64.URLEncoding.EncodeToString(b))
		add(base64.RawURLEncoding.EncodeToString(b))
		add(url.QueryEscape(v))
		add(url.PathEscape(v))
		if strings.ContainsAny(v, "\r\n") {
			for _, ln := range strings.FieldsFunc(v, func(r rune) bool { return r == '\n' || r == '\r' }) {
				add(ln)
			}
		}
	}
	return out
}

// matcher is a single-pass Aho-Corasick automaton (longest match wins at a position).
type matcher struct {
	edge []map[byte]int32
	fail []int32
	out  []int // length of longest pattern ending here (0 = none)
}

func newMatcher(pats []string) *matcher {
	sort.Strings(pats)
	m := &matcher{edge: []map[byte]int32{{}}, fail: []int32{0}, out: []int{0}}
	for _, p := range pats {
		s := int32(0)
		for i := 0; i < len(p); i++ {
			nx, ok := m.edge[s][p[i]]
			if !ok {
				nx = int32(len(m.edge))
				m.edge = append(m.edge, map[byte]int32{})
				m.fail = append(m.fail, 0)
				m.out = append(m.out, 0)
				m.edge[s][p[i]] = nx
			}
			s = nx
		}
		if len(p) > m.out[s] {
			m.out[s] = len(p)
		}
	}
	queue := []int32{}
	for _, c := range m.edge[0] {
		queue = append(queue, c)
	}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		for b, c := range m.edge[s] {
			f := m.fail[s]
			for {
				if nx, ok := m.edge[f][b]; ok && nx != c {
					m.fail[c] = nx
					break
				}
				if f == 0 {
					m.fail[c] = 0
					break
				}
				f = m.fail[f]
			}
			if o := m.out[m.fail[c]]; o > m.out[c] {
				m.out[c] = o
			}
			queue = append(queue, c)
		}
	}
	return m
}

// mask replaces matches; overlapping matches are merged into one replacement.
func (m *matcher) mask(text string) string {
	type span struct{ a, b int }
	var spans []span
	s := int32(0)
	for i := 0; i < len(text); i++ {
		c := text[i]
		for {
			if nx, ok := m.edge[s][c]; ok {
				s = nx
				break
			}
			if s == 0 {
				break
			}
			s = m.fail[s]
		}
		if l := m.out[s]; l > 0 {
			sp := span{i + 1 - l, i + 1}
			if n := len(spans); n > 0 && sp.a <= spans[n-1].b {
				if sp.a < spans[n-1].a {
					spans[n-1].a = sp.a
				}
				if sp.b > spans[n-1].b {
					spans[n-1].b = sp.b
				}
			} else {
				spans = append(spans, sp)
			}
		}
	}
	if len(spans) == 0 {
		return text
	}
	var sb strings.Builder
	last := 0
	for _, sp := range spans {
		sb.WriteString(text[last:sp.a])
		sb.WriteString(Replacement)
		last = sp.b
	}
	sb.WriteString(text[last:])
	return sb.String()
}
