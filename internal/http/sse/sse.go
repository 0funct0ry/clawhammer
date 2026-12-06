// Package sse is the small Server-Sent Events writer shared by log streaming (M13)
// and the event stream (M16).
package sse

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
)

// HeartbeatEvery is the interval of the `: hb` comment that keeps proxies from closing idle streams.
const HeartbeatEvery = 15 // seconds

// Writer writes SSE frames and flushes after each.
type Writer struct {
	w http.ResponseWriter
	f http.Flusher
}

// New prepares w for streaming; ok is false when the connection cannot flush.
func New(w http.ResponseWriter) (*Writer, bool) {
	f, ok := w.(http.Flusher)
	if !ok {
		return nil, false
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	f.Flush()
	return &Writer{w: w, f: f}, true
}

// Event writes one frame. id may be empty; data is JSON-encoded unless it is a string.
func (s *Writer) Event(id, name string, data any) error {
	var b []byte
	if str, ok := data.(string); ok {
		b = []byte(str)
	} else {
		var err error
		if b, err = json.Marshal(data); err != nil {
			return err
		}
	}
	var sb strings.Builder
	if id != "" {
		fmt.Fprintf(&sb, "id: %s\n", id)
	}
	if name != "" {
		fmt.Fprintf(&sb, "event: %s\n", name)
	}
	for _, ln := range strings.Split(string(b), "\n") {
		fmt.Fprintf(&sb, "data: %s\n", ln)
	}
	sb.WriteString("\n")
	_, err := s.w.Write([]byte(sb.String()))
	s.f.Flush()
	return err
}

// Heartbeat writes the `: hb` comment.
func (s *Writer) Heartbeat() error {
	_, err := s.w.Write([]byte(": hb\n\n"))
	s.f.Flush()
	return err
}

// Limiter caps concurrent SSE connections server-wide.
type Limiter struct {
	max int64
	cur atomic.Int64
}

// NewLimiter returns a Limiter allowing max connections (0 = unlimited).
func NewLimiter(max int) *Limiter { return &Limiter{max: int64(max)} }

// Active is the number of open connections.
func (l *Limiter) Active() int64 { return l.cur.Load() }

// Acquire reserves a slot; the returned func releases it. ok is false at the cap.
func (l *Limiter) Acquire() (release func(), ok bool) {
	if l.max > 0 && l.cur.Add(1) > l.max {
		l.cur.Add(-1)
		return nil, false
	}
	if l.max <= 0 {
		l.cur.Add(1)
	}
	return func() { l.cur.Add(-1) }, true
}
