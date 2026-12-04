package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Clock lets tests replace waiting.
type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }
func (realClock) Sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// StatusError is a non-2xx answer.
type StatusError struct {
	Code int
	URL  string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("provider answered %d for %s", e.Code, e.URL)
}

const (
	maxAttempts   = 6 // first try + 5 retries
	maxRateWait   = time.Hour
	lowRateMargin = 5
)

// core is the shared GET machinery: auth, retries, rate limits, body caps.
type core struct {
	cfg     Config
	auth    string // Authorization header value
	remain  int    // last X-RateLimit-Remaining, -1 unknown
	resetAt time.Time
}

func newCore(cfg Config, scheme string) *core {
	c := &core{cfg: cfg, remain: -1}
	if cfg.Token != "" {
		c.auth = scheme + " " + cfg.Token
	}
	return c
}

func (c *core) backoff(n int) time.Duration {
	d := 500 * time.Millisecond << n
	return d + time.Duration(rand.Int63n(int64(d/2)+1))
}

func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	if v == "" {
		return 0, false
	}
	if s, err := strconv.Atoi(v); err == nil {
		return time.Duration(s) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		return t.Sub(now), true
	}
	return 0, false
}

// get performs a GET with retry, rate-limit and backoff handling. The caller closes the body.
func (c *core) get(ctx context.Context, rawurl, accept string) (*http.Response, error) {
	if c.remain >= 0 && c.remain < lowRateMargin && c.resetAt.After(c.cfg.Clock.Now()) {
		if err := c.cfg.Clock.Sleep(ctx, minDur(c.resetAt.Sub(c.cfg.Clock.Now()), maxRateWait)); err != nil {
			return nil, err
		}
	}
	var last error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
		if err != nil {
			return nil, err
		}
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		req.Header.Set("User-Agent", "clawhammer-migrate")
		if c.auth != "" {
			req.Header.Set("Authorization", c.auth)
		}
		resp, err := c.cfg.HTTP.Do(req)
		if err != nil {
			last = scrub(err, c.cfg.Token)
			if serr := c.cfg.Clock.Sleep(ctx, c.backoff(attempt)); serr != nil {
				return nil, serr
			}
			continue
		}
		c.noteRate(resp)
		switch {
		case resp.StatusCode < 300:
			return resp, nil
		case resp.StatusCode == 429 || (resp.StatusCode == 403 && (resp.Header.Get("Retry-After") != "" || resp.Header.Get("X-RateLimit-Remaining") == "0")):
			wait, ok := parseRetryAfter(resp.Header.Get("Retry-After"), c.cfg.Clock.Now())
			if !ok {
				wait = c.resetAt.Sub(c.cfg.Clock.Now())
				if wait <= 0 {
					wait = c.backoff(attempt)
				}
			}
			resp.Body.Close()
			last = &StatusError{resp.StatusCode, redact(rawurl)}
			if serr := c.cfg.Clock.Sleep(ctx, minDur(wait, maxRateWait)); serr != nil {
				return nil, serr
			}
		case resp.StatusCode >= 500:
			resp.Body.Close()
			last = &StatusError{resp.StatusCode, redact(rawurl)}
			if serr := c.cfg.Clock.Sleep(ctx, c.backoff(attempt)); serr != nil {
				return nil, serr
			}
		default: // 4xx other than rate limits: no retry
			resp.Body.Close()
			return nil, &StatusError{resp.StatusCode, redact(rawurl)}
		}
	}
	return nil, last
}

func (c *core) noteRate(r *http.Response) {
	if v := r.Header.Get("X-RateLimit-Remaining"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.remain = n
		}
	}
	if v := r.Header.Get("X-RateLimit-Reset"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			c.resetAt = time.Unix(n, 0)
		}
	}
}

func minDur(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

// getJSON decodes a capped JSON body into v and returns the response headers.
func (c *core) getJSON(ctx context.Context, rawurl string, v any) (http.Header, error) {
	resp, err := c.get(ctx, rawurl, "application/json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(io.LimitReader(resp.Body, c.cfg.MaxBody)).Decode(v); err != nil {
		return nil, fmt.Errorf("decoding %s: %w", redact(rawurl), err)
	}
	return resp.Header, nil
}

// redact keeps URLs free of query secrets in errors.
func redact(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "(url)"
	}
	u.User, u.RawQuery = nil, ""
	return u.String()
}

func scrub(err error, token string) error {
	if token == "" {
		return err
	}
	return fmt.Errorf("%s", strings.ReplaceAll(err.Error(), token, "***"))
}

// nextLink extracts rel="next" from a Link header.
func nextLink(h http.Header) string {
	return relLink(h, "next")
}

func relLink(h http.Header, rel string) string {
	for _, part := range strings.Split(h.Get("Link"), ",") {
		seg := strings.Split(strings.TrimSpace(part), ";")
		if len(seg) < 2 {
			continue
		}
		for _, p := range seg[1:] {
			if strings.TrimSpace(p) == `rel="`+rel+`"` {
				return strings.Trim(strings.TrimSpace(seg[0]), "<>")
			}
		}
	}
	return ""
}

// linkPages walks Link rel=next, decoding each page into []T and handing it to fn.
func linkPages[T any](ctx context.Context, c *core, first string, fn func([]T) error) error {
	next := first
	for next != "" {
		var page []T
		h, err := c.getJSON(ctx, next, &page)
		if err != nil {
			return err
		}
		if len(page) > 0 {
			if err := fn(page); err != nil {
				return err
			}
		}
		next = nextLink(h)
	}
	return nil
}

// numberedPages walks page=N&limit=M until an empty page (Gitea's default cap is not trusted).
func numberedPages[T any](ctx context.Context, c *core, base string, limit int, fn func([]T) error) error {
	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}
	for page := 1; ; page++ {
		var items []T
		if _, err := c.getJSON(ctx, fmt.Sprintf("%s%spage=%d&limit=%d", base, sep, page, limit), &items); err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		if err := fn(items); err != nil {
			return err
		}
	}
}

// lastPageCount counts a GitHub list with per_page=1 and the Link last page (no search API).
func (c *core) lastPageCount(ctx context.Context, rawurl string) (int, error) {
	sep := "?"
	if strings.Contains(rawurl, "?") {
		sep = "&"
	}
	var page []json.RawMessage
	h, err := c.getJSON(ctx, rawurl+sep+"per_page=1", &page)
	if err != nil {
		return -1, err
	}
	if last := relLink(h, "last"); last != "" {
		if u, err := url.Parse(last); err == nil {
			if n, err := strconv.Atoi(u.Query().Get("page")); err == nil {
				return n, nil
			}
		}
	}
	return len(page), nil
}
