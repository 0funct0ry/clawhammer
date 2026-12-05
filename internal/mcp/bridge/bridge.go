// Package bridge implements `clawhammer mcp`: a stdio-to-Streamable-HTTP relay (M19, D9).
// It is not a second server: every JSON-RPC frame read from stdin is POSTed to the
// server's /mcp endpoint with the stored token and every frame the server returns
// (or streams) is written to stdout. Stdout carries protocol frames only.
package bridge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Config is everything the bridge needs.
type Config struct {
	Base          string // server base URL, e.g. https://git.example.com
	Token         string // never printed or logged
	Path          string // endpoint path, default /mcp
	Toolsets      []string
	ReadOnly      bool
	AllowInsecure bool // permit plain http to a non-loopback host

	In  io.Reader
	Out io.Writer // protocol frames only
	Err io.Writer // diagnostics (never the token)

	HTTP    *http.Client
	Backoff func(attempt int) time.Duration // GET stream reconnect delay
}

const maxFrame = 8 << 20

// Endpoint returns the URL requests are sent to, with the narrowing query.
func (c *Config) Endpoint() (string, error) {
	u, err := url.Parse(c.Base)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid server URL %q", c.Base)
	}
	if u.Scheme == "http" && !c.AllowInsecure {
		host, _, e := net.SplitHostPort(u.Host)
		if e != nil {
			host = u.Hostname()
		}
		if ip := net.ParseIP(host); !(host == "localhost" || strings.HasSuffix(host, ".localhost") || (ip != nil && ip.IsLoopback())) {
			return "", errors.New("refusing to send the token over plain http to a non-loopback host; use https (or set allow_http = true for the host in hosts.toml)")
		}
	}
	p := c.Path
	if p == "" {
		p = "/mcp"
	}
	u.Path = strings.TrimRight(u.Path, "/") + p
	q := url.Values{}
	if len(c.Toolsets) > 0 {
		q.Set("toolsets", strings.Join(c.Toolsets, ","))
	}
	if c.ReadOnly {
		q.Set("readonly", "1")
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

type bridge struct {
	cfg Config
	url string
	hc  *http.Client

	outMu sync.Mutex

	mu      sync.Mutex
	session string
	proto   string
	stream  bool
}

// Run relays until stdin closes, then ends the session.
func Run(ctx context.Context, cfg Config) error {
	ep, err := cfg.Endpoint()
	if err != nil {
		return err
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{}
	}
	if cfg.Backoff == nil {
		cfg.Backoff = func(n int) time.Duration {
			return min(time.Duration(1<<min(n, 5))*500*time.Millisecond, 15*time.Second)
		}
	}
	b := &bridge{cfg: cfg, url: ep, hc: cfg.HTTP}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	sem := make(chan struct{}, 16)
	var wg sync.WaitGroup
	sc := bufio.NewScanner(cfg.In)
	sc.Buffer(make([]byte, 64<<10), maxFrame)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		frame := append([]byte(nil), line...)
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-sem; wg.Done() }()
			b.forward(ctx, frame)
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
	}
	b.end()
	cancel()
	if err := sc.Err(); err != nil {
		return fmt.Errorf("reading stdin: %w", err)
	}
	return nil
}

func (b *bridge) logf(format string, a ...any) {
	if b.cfg.Err != nil {
		fmt.Fprintf(b.cfg.Err, "clawhammer mcp: "+format+"\n", a...)
	}
}

func (b *bridge) emit(frame []byte) {
	var buf bytes.Buffer
	if json.Compact(&buf, frame) != nil {
		b.logf("dropping a non-JSON frame from the server")
		return
	}
	buf.WriteByte('\n')
	b.outMu.Lock()
	_, _ = b.cfg.Out.Write(buf.Bytes())
	b.outMu.Unlock()
}

func (b *bridge) request(ctx context.Context, method string, body []byte) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, b.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+b.cfg.Token)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
	}
	b.mu.Lock()
	if b.session != "" {
		req.Header.Set("Mcp-Session-Id", b.session)
	}
	if b.proto != "" {
		req.Header.Set("Mcp-Protocol-Version", b.proto)
	}
	b.mu.Unlock()
	return req, nil
}

type head struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Result struct {
		ProtocolVersion string `json:"protocolVersion"`
	} `json:"result"`
}

// forward posts one frame and relays the answer.
func (b *bridge) forward(ctx context.Context, frame []byte) {
	var h head
	_ = json.Unmarshal(frame, &h)
	hasID := len(h.ID) > 0 && string(h.ID) != "null"
	req, err := b.request(ctx, http.MethodPost, frame)
	if err != nil {
		b.fail(h.ID, hasID, err.Error())
		return
	}
	resp, err := b.hc.Do(req)
	if err != nil {
		b.fail(h.ID, hasID, "cannot reach the server: "+scrub(err, b.cfg.Token))
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b.fail(h.ID, hasID, b.explain(resp))
		return
	}
	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
		b.mu.Lock()
		b.session = sid
		b.mu.Unlock()
	}
	if resp.StatusCode == http.StatusAccepted {
		return
	}
	relay := func(data []byte) {
		var rh head
		if json.Unmarshal(data, &rh) == nil && rh.Result.ProtocolVersion != "" && h.Method == "initialize" {
			b.mu.Lock()
			b.proto = rh.Result.ProtocolVersion
			b.mu.Unlock()
			b.startStream(ctx)
		}
		b.emit(data)
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		readSSE(resp.Body, relay)
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFrame))
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		return
	}
	relay(data)
}

func (b *bridge) startStream(ctx context.Context) {
	b.mu.Lock()
	if b.stream {
		b.mu.Unlock()
		return
	}
	b.stream = true
	b.mu.Unlock()
	go func() {
		for attempt := 0; ctx.Err() == nil; attempt++ {
			req, err := b.request(ctx, http.MethodGet, nil)
			if err != nil {
				return
			}
			req.Header.Set("Accept", "text/event-stream")
			resp, err := b.hc.Do(req)
			if err == nil {
				if resp.StatusCode == http.StatusOK {
					attempt = 0
					readSSE(resp.Body, b.emit)
				} else if resp.StatusCode == 404 || resp.StatusCode == 401 || resp.StatusCode == 403 || resp.StatusCode == 405 {
					resp.Body.Close()
					return // no stream available, or the session is gone
				}
				resp.Body.Close()
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(b.cfg.Backoff(attempt)):
			}
		}
	}()
}

// end sends DELETE for the session (stdin closed).
func (b *bridge) end() {
	b.mu.Lock()
	sid := b.session
	b.mu.Unlock()
	if sid == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := b.request(ctx, http.MethodDelete, nil)
	if err != nil {
		return
	}
	if resp, err := b.hc.Do(req); err == nil {
		resp.Body.Close()
	}
}

// fail answers a request with a JSON-RPC error; notifications are only logged.
func (b *bridge) fail(id json.RawMessage, hasID bool, msg string) {
	b.logf("%s", msg)
	if !hasID {
		return
	}
	out, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(id), "error": map[string]any{"code": -32000, "message": msg}})
	b.emit(out)
}

// explain maps the server's refusals to one-line fixes (D9).
func (b *bridge) explain(resp *http.Response) string {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	var p struct {
		Rule, Detail string
	}
	_ = json.Unmarshal(body, &p)
	b.mu.Lock()
	had := b.session != ""
	b.mu.Unlock()
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return "the server rejected the token: run `clawhammer auth login` (or set CLAWHAMMER_TOKEN)"
	case http.StatusForbidden:
		if p.Rule == "token.scope_missing" {
			return "the token lacks the `mcp` scope: create a token with scope mcp"
		}
		if p.Rule == "mcp.origin" {
			return "the server refused the request origin"
		}
		return "the server refused the request (403 " + p.Rule + ")"
	case http.StatusNotFound:
		if had {
			return "the MCP session expired on the server: restart the MCP client"
		}
		return "MCP is disabled on this server (mcp.enabled=false) or the path is wrong"
	case http.StatusTooManyRequests:
		return "the server is rate limiting this token or has too many MCP sessions: retry shortly"
	}
	d := p.Detail
	if d == "" {
		d = http.StatusText(resp.StatusCode)
	}
	return fmt.Sprintf("server error %d: %s", resp.StatusCode, d)
}

func scrub(err error, token string) string {
	s := err.Error()
	if token != "" {
		s = strings.ReplaceAll(s, token, "***")
	}
	return s
}

// readSSE calls fn with the data of each event.
func readSSE(r io.Reader, fn func([]byte)) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), maxFrame)
	var data []string
	flush := func() {
		if len(data) > 0 {
			fn([]byte(strings.Join(data, "\n")))
			data = data[:0]
		}
	}
	for sc.Scan() {
		l := sc.Text()
		switch {
		case l == "":
			flush()
		case strings.HasPrefix(l, "data:"):
			data = append(data, strings.TrimPrefix(strings.TrimPrefix(l, "data:"), " "))
		}
	}
	flush()
}
