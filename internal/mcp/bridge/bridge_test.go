package bridge

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const secret = "chp_supersecrettoken"

type fake struct {
	mu      sync.Mutex
	posts   []string
	deleted bool
	auth    []string
	status  int
	sse     bool
	getHits int
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.auth = append(f.auth, r.Header.Get("Authorization"))
	if f.status != 0 {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(`{"rule":"token.scope_missing","detail":"x"}`))
		return
	}
	switch r.Method {
	case http.MethodDelete:
		f.deleted = true
		w.WriteHeader(200)
	case http.MethodGet:
		f.getHits++
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = io.WriteString(w, "data: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/resources/updated\",\"params\":{\"uri\":\"u\"}}\n\n")
		w.(http.Flusher).Flush()
	case http.MethodPost:
		b, _ := io.ReadAll(r.Body)
		f.posts = append(f.posts, string(b)+"|sid="+r.Header.Get("Mcp-Session-Id")+"|v="+r.Header.Get("Mcp-Protocol-Version"))
		switch {
		case strings.Contains(string(b), `"initialize"`):
			w.Header().Set("Mcp-Session-Id", "S1")
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-06-18"}}`)
		case strings.Contains(string(b), `"id"`):
			if f.sse {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, "data: {\"jsonrpc\":\"2.0\",\"id\":2,\"result\":{\"ok\":true}}\n\n")
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "{\"jsonrpc\":\"2.0\",\"id\":2,\n \"result\":{\"ok\":true}}")
		default:
			w.WriteHeader(202)
		}
	}
}

func run(t *testing.T, f *fake, in string, mod func(*Config)) (string, string, error) {
	t.Helper()
	ts := httptest.NewServer(f)
	defer ts.Close()
	var out, errb bytes.Buffer
	cfg := Config{Base: ts.URL, Token: secret, In: strings.NewReader(in), Out: &out, Err: &errb, Backoff: func(int) time.Duration { return 10 * time.Millisecond }}
	if mod != nil {
		mod(&cfg)
	}
	err := Run(context.Background(), cfg)
	return out.String(), errb.String(), err
}

func lines(s string) []string {
	var out []string
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		out = append(out, sc.Text())
	}
	return out
}

func TestRelaySessionNotificationsAndDelete(t *testing.T) {
	f := &fake{}
	// the second request goes after the first has been answered: feed stdin through a pipe
	pr, pw := io.Pipe()
	ts := httptest.NewServer(f)
	defer ts.Close()
	var out syncBuf
	var errb bytes.Buffer
	done := make(chan error, 1)
	go func() {
		done <- Run(context.Background(), Config{Base: ts.URL, Token: secret, In: pr, Out: &out, Err: &errb, Backoff: func(int) time.Duration { return 10 * time.Millisecond }})
	}()
	_, _ = io.WriteString(pw, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`+"\n")
	waitFor(t, func() bool { return strings.Contains(out.String(), `"protocolVersion"`) })
	_, _ = io.WriteString(pw, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n")
	_, _ = io.WriteString(pw, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`+"\n")
	waitFor(t, func() bool {
		return strings.Contains(out.String(), `"ok":true`) && strings.Contains(out.String(), "resources/updated")
	})
	pw.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.deleted {
		t.Fatal("stdin EOF must DELETE the session")
	}
	if !strings.Contains(f.posts[2], "sid=S1") || !strings.Contains(f.posts[2], "v=2025-06-18") {
		t.Fatalf("session and protocol headers not forwarded: %v", f.posts)
	}
	for _, a := range f.auth {
		if a != "Bearer "+secret {
			t.Fatalf("auth header %q", a)
		}
	}
	for _, l := range lines(out.String()) { // stdout purity: one JSON frame per line, nothing else
		if !strings.HasPrefix(l, "{") || !strings.HasSuffix(l, "}") {
			t.Fatalf("non-frame on stdout: %q", l)
		}
	}
	if strings.Contains(out.String()+errb.String(), secret) {
		t.Fatal("token leaked")
	}
}

func TestSSEResponse(t *testing.T) {
	out, _, err := run(t, &fake{sse: true}, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`+"\n", nil)
	if err != nil || !strings.Contains(out, `"ok":true`) {
		t.Fatal(err, out)
	}
}

func TestErrorMapping(t *testing.T) {
	cases := map[int]string{401: "auth login", 403: "mcp` scope", 404: "disabled", 429: "rate limiting"}
	for code, want := range cases {
		out, errs, _ := run(t, &fake{status: code}, `{"jsonrpc":"2.0","id":7,"method":"tools/list"}`+"\n", nil)
		if !strings.Contains(out, `"id":7`) || !strings.Contains(out, `"error"`) || !strings.Contains(out, want) {
			t.Fatalf("%d: %s", code, out)
		}
		if strings.Contains(out+errs, secret) {
			t.Fatal("token leaked")
		}
	}
	// a notification that fails is only logged
	out, errs, _ := run(t, &fake{status: 401}, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n", nil)
	if out != "" || !strings.Contains(errs, "auth login") {
		t.Fatalf("out=%q err=%q", out, errs)
	}
}

func TestEndpointRules(t *testing.T) {
	if _, err := (&Config{Base: "http://git.example.com", Token: secret}).Endpoint(); err == nil {
		t.Fatal("plain http to a remote host must be refused")
	}
	if _, err := (&Config{Base: "http://git.example.com", AllowInsecure: true}).Endpoint(); err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"http://localhost:3000", "http://127.0.0.1:3000", "http://[::1]:3000", "https://git.example.com"} {
		if _, err := (&Config{Base: h}).Endpoint(); err != nil {
			t.Fatal(h, err)
		}
	}
	u, _ := (&Config{Base: "https://g.example.com/sub/", Toolsets: []string{"issues", "pulls"}, ReadOnly: true}).Endpoint()
	if u != "https://g.example.com/sub/mcp?readonly=1&toolsets=issues%2Cpulls" {
		t.Fatal(u)
	}
	if err := Run(context.Background(), Config{Base: "http://git.example.com", In: strings.NewReader(""), Out: io.Discard}); err == nil || strings.Contains(err.Error(), secret) {
		t.Fatal("Run must refuse plain http", err)
	}
}

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for i := 0; i < 300; i++ {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out")
}
