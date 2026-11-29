package sse

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriter(t *testing.T) {
	rec := httptest.NewRecorder()
	w, ok := New(rec)
	if !ok {
		t.Fatal("recorder flushes")
	}
	_ = w.Event("7", "line", map[string]int{"n": 7})
	_ = w.Heartbeat()
	body := rec.Body.String()
	if !strings.Contains(body, "id: 7\nevent: line\ndata: {\"n\":7}\n\n") || !strings.HasSuffix(body, ": hb\n\n") {
		t.Fatalf("%q", body)
	}
	if rec.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatal("content type")
	}
}

func TestLimiter(t *testing.T) {
	l := NewLimiter(2)
	r1, _ := l.Acquire()
	_, ok2 := l.Acquire()
	if _, ok3 := l.Acquire(); !ok2 || ok3 {
		t.Fatal("cap not enforced")
	}
	r1()
	if _, ok := l.Acquire(); !ok {
		t.Fatal("release must free a slot")
	}
}
