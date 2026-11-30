// Package httpclient is the standalone Runner's side of the HTTP protocol (SPEC §13.9): an
// implementation of proto.Server over /api/v1/runner, plus Job-scoped Artifact and cache storage.
package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/runner/ci"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

// ErrorStatus is a non-2xx answer.
type ErrorStatus struct {
	Status  int
	Rule    string
	Message string
}

func (e *ErrorStatus) Error() string { return e.Message }

// Gone reports that the server no longer recognises this Runner or Job (401, 403 or 404).
func (e *ErrorStatus) Gone() bool {
	return e.Status == http.StatusUnauthorized || e.Status == http.StatusForbidden || e.Status == http.StatusNotFound
}

// Unauthorized reports a 401: the Runner token is wrong or the Runner was removed.
func (e *ErrorStatus) Unauthorized() bool { return e.Status == http.StatusUnauthorized }

// Client talks to one server as one Runner.
type Client struct {
	Base, Token, RunnerID string
	// HTTP has no overall timeout: claims are long polls and uploads are streamed. Calls are bounded by their context.
	HTTP *http.Client

	mu   sync.Mutex
	info proto.RunnerInfo
}

var _ proto.Server = (*Client)(nil)

// New returns a Client for an already registered Runner.
func New(base, token, runnerID string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), Token: token, RunnerID: runnerID, HTTP: &http.Client{}}
}

func (c *Client) do(ctx context.Context, method, path string, body io.Reader, ctype string, contentLength int64) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.Base+"/api/v1/runner"+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set(ProtocolHeader, strconv.Itoa(proto.Version))
	req.Header.Set("Accept", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	if contentLength >= 0 && body != nil {
		req.ContentLength = contentLength
	}
	res, err := c.HTTP.Do(req)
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
			msg = p.Title
		}
		if msg == "" {
			msg = res.Status
		}
		return nil, &ErrorStatus{Status: res.StatusCode, Rule: p.Rule, Message: msg}
	}
	return res, nil
}

// ProtocolHeader is the header carrying the protocol version.
const ProtocolHeader = "X-Clawhammer-Protocol"

func (c *Client) json(ctx context.Context, method, path string, in, out any) error {
	var rd io.Reader
	var n int64 = -1
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		rd, n = bytes.NewReader(b), int64(len(b))
	}
	res, err := c.do(ctx, method, path, rd, "application/json", n)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if out != nil && res.StatusCode != http.StatusNoContent {
		return json.NewDecoder(res.Body).Decode(out)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	return nil
}

// RegisterRequest is what a new Runner reports to the server.
type RegisterRequest struct {
	Token          string   `json:"token"`
	Name           string   `json:"name"`
	Labels         []string `json:"labels"`
	Version        string   `json:"version"`
	OS             string   `json:"os"`
	Arch           string   `json:"arch"`
	MaxConcurrency int      `json:"max_concurrency"`
	AllowShell     bool     `json:"allow_shell"`
	Executor       string   `json:"executor"`
}

// Registered is the server's answer: the Runner's id and its bearer token (shown only once).
type Registered struct {
	RunnerID    string `json:"runner_id"`
	RunnerToken string `json:"runner_token"`
	Name        string `json:"name"`
	Scope       string `json:"scope"`
}

// Register exchanges a registration token for a Runner token.
func Register(ctx context.Context, base string, req RegisterRequest) (*Registered, error) {
	c := New(base, "", "")
	body := struct {
		RegisterRequest
		Protocol int `json:"protocol"`
	}{req, proto.Version}
	var out Registered
	if err := c.json(ctx, http.MethodPost, "/register", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Register implements proto.Server for a Runner that is already registered: it remembers what the
// agent reports (status, labels, version) and sends it with the next claim. It makes no request.
func (c *Client) Register(_ context.Context, in proto.RunnerInfo) (string, error) {
	c.mu.Lock()
	c.info = in
	c.mu.Unlock()
	return c.RunnerID, nil
}

type claimBody struct {
	Status         string   `json:"status"`
	StatusDetail   string   `json:"status_detail"`
	Labels         []string `json:"labels"`
	Version        string   `json:"version"`
	Executor       string   `json:"executor,omitempty"`
	AllowShell     bool     `json:"allow_shell"`
	MaxConcurrency int      `json:"max_concurrency,omitempty"`
	OS             string   `json:"os,omitempty"`
	Arch           string   `json:"arch,omitempty"`
}

func (c *Client) claimBody() claimBody {
	c.mu.Lock()
	defer c.mu.Unlock()
	return claimBody{Status: c.info.Status, StatusDetail: c.info.StatusDetail, Labels: c.info.Labels, Version: c.info.Version, Executor: c.info.Executor,
		AllowShell: c.info.AllowShell, MaxConcurrency: c.info.MaxConcurrency, OS: c.info.OS, Arch: c.info.Arch}
}

// ReportStatus sends the Runner's state without claiming a Job (how an unavailable Runner reports in).
func (c *Client) ReportStatus(ctx context.Context) error {
	return c.json(ctx, http.MethodPost, "/claim?idle=1", c.claimBody(), nil)
}

// Claim long-polls for a Job (the server holds the request up to wait, at most 30 s).
func (c *Client) Claim(ctx context.Context, _ string, wait time.Duration) (*proto.JobPayload, error) {
	secs := int(wait / time.Second)
	if secs > 30 {
		secs = 30
	}
	b, _ := json.Marshal(c.claimBody())
	res, err := c.do(ctx, http.MethodPost, "/claim?wait="+strconv.Itoa(secs), bytes.NewReader(b), "application/json", int64(len(b)))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	var p proto.JobPayload
	if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

func jobPath(id, rest string) string { return "/jobs/" + url.PathEscape(id) + rest }

// Start implements proto.Server.
func (c *Client) Start(ctx context.Context, jobID string, timeout time.Duration) error {
	return c.json(ctx, http.MethodPost, jobPath(jobID, "/start"), map[string]int64{"timeout_ms": timeout.Milliseconds()}, nil)
}

// Heartbeat implements proto.Server.
func (c *Client) Heartbeat(ctx context.Context, jobID string) (bool, error) {
	var out struct {
		Cancel bool `json:"cancel"`
	}
	err := c.json(ctx, http.MethodPost, jobPath(jobID, "/heartbeat"), nil, &out)
	return out.Cancel, err
}

// maxBatch is the server's limit per log request, minus slack.
const maxBatch = 60 << 10

// AppendLogs sends lines as NDJSON, split into batches under the server's 64 KiB limit.
func (c *Client) AppendLogs(ctx context.Context, jobID string, attempt int, batch []proto.LogLine) error {
	var buf bytes.Buffer
	flush := func() error {
		if buf.Len() == 0 {
			return nil
		}
		res, err := c.do(ctx, http.MethodPost, jobPath(jobID, "/logs?attempt="+strconv.Itoa(attempt)), bytes.NewReader(buf.Bytes()), "application/x-ndjson", int64(buf.Len()))
		buf.Reset()
		if err != nil {
			return err
		}
		return res.Body.Close()
	}
	for _, l := range batch {
		b, err := json.Marshal(l)
		if err != nil {
			return err
		}
		if buf.Len() > 0 && buf.Len()+len(b)+1 > maxBatch {
			if err := flush(); err != nil {
				return err
			}
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	return flush()
}

// StepUpdate implements proto.Server.
func (c *Client) StepUpdate(ctx context.Context, jobID string, u proto.StepUpdate) error {
	return c.json(ctx, http.MethodPost, jobPath(jobID, "/steps/"+strconv.Itoa(u.Idx)), u, nil)
}

// Complete implements proto.Server.
func (c *Client) Complete(ctx context.Context, jobID string, res proto.Result) error {
	return c.json(ctx, http.MethodPost, jobPath(jobID, "/complete"), res, nil)
}

// ReportArtifact implements proto.Server.
func (c *Client) ReportArtifact(ctx context.Context, jobID string, a proto.ArtifactReport) error {
	return c.json(ctx, http.MethodPost, jobPath(jobID, "/artifacts"), a, nil)
}

// ReportFiles implements proto.Server. A 404 from an older server surfaces as an error the Runner logs.
func (c *Client) ReportFiles(ctx context.Context, jobID string, files []proto.ReportFile) error {
	return c.json(ctx, http.MethodPost, jobPath(jobID, "/reports"), files, nil)
}

// CommitCache implements proto.Server.
func (c *Client) CommitCache(ctx context.Context, jobID string, cc proto.CacheCommit) error {
	return c.json(ctx, http.MethodPost, jobPath(jobID, "/cache/commit"), cc, nil)
}

// SetCacheResults implements proto.Server.
func (c *Client) SetCacheResults(ctx context.Context, jobID string, rs []proto.CacheResult) error {
	return c.json(ctx, http.MethodPost, jobPath(jobID, "/cache/results"), rs, nil)
}

// JobStorage returns storage for one Job: objects stream through the server's /blob endpoints, which
// only allow the Job's own Artifact keys and its Repository's cache keys.
func (c *Client) JobStorage(jobID string) ci.Storage { return &jobStorage{c: c, jobID: jobID} }

type jobStorage struct {
	c     *Client
	jobID string
}

func (s *jobStorage) path(key string) string {
	return jobPath(s.jobID, "/blob?key="+url.QueryEscape(key))
}

func (s *jobStorage) PutStream(ctx context.Context, key string, r io.Reader, size int64) (int64, error) {
	res, err := s.c.do(ctx, http.MethodPut, s.path(key), r, "application/octet-stream", size)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	var out struct {
		Size int64 `json:"size"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return 0, err
	}
	return out.Size, nil
}

func (s *jobStorage) Open(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error) {
	res, err := s.c.do(ctx, http.MethodGet, s.path(key), nil, "", -1)
	if err != nil {
		return nil, err
	}
	if offset > 0 {
		if _, err := io.CopyN(io.Discard, res.Body, offset); err != nil {
			res.Body.Close()
			return nil, err
		}
	}
	if length >= 0 {
		return struct {
			io.Reader
			io.Closer
		}{io.LimitReader(res.Body, length), res.Body}, nil
	}
	return res.Body, nil
}

func (s *jobStorage) Delete(ctx context.Context, key string) error {
	res, err := s.c.do(ctx, http.MethodDelete, s.path(key), nil, "", -1)
	if err != nil {
		return err
	}
	return res.Body.Close()
}
