package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// APIError is a non-2xx answer carrying the problem+json rule code.
type APIError struct {
	Status  int
	Rule    string
	Message string
}

func (e *APIError) Error() string { return e.Message }

// Client calls the REST API with a Personal Access Token.
type Client struct {
	Base  string
	Token string
	HTTP  *http.Client
}

// New returns a Client for a normalized base URL.
func New(base, token string) *Client {
	return &Client{Base: base, Token: token, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// Do performs a JSON request; out (optional) receives the decoded 2xx body.
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	return c.DoWith(ctx, method, path, nil, body, out)
}

// DoWith is Do with extra request headers (for example If-Match).
func (c *Client) DoWith(ctx context.Context, method, path string, headers map[string]string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+"/api/v1"+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach %s: %w", c.Base, err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode >= 300 {
		var p struct{ Rule, Detail, Title string }
		_ = json.Unmarshal(data, &p)
		msg := p.Detail
		if msg == "" {
			msg = p.Title
		}
		if msg == "" {
			msg = res.Status
		}
		return &APIError{Status: res.StatusCode, Rule: p.Rule, Message: msg}
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

// Stream opens a GET for non-JSON bodies (plain text, Server-Sent Events) without the client's
// overall timeout. Extra headers are sent as given. A non-2xx answer is returned as an APIError.
func (c *Client) Stream(ctx context.Context, path string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.Base+"/api/v1"+path, nil)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	hc := &http.Client{Transport: c.HTTP.Transport}
	res, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot reach %s: %w", c.Base, err)
	}
	if res.StatusCode >= 300 {
		defer res.Body.Close()
		data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<16))
		var p struct{ Rule, Detail, Title string }
		_ = json.Unmarshal(data, &p)
		msg := p.Detail
		if msg == "" {
			msg = res.Status
		}
		return nil, &APIError{Status: res.StatusCode, Rule: p.Rule, Message: msg}
	}
	return res, nil
}
