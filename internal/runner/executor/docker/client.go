// Package docker is a minimal in-tree Docker Engine API client (fixed API v1.41, unix socket and
// plain TCP) covering what the container executor needs. It also talks to Podman's compatible API.
// clawhammer never runs a docker binary (CLAUDE.md rule 2).
package docker

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/runner/ci"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// APIVersion is the fixed Engine API version prefix (Docker 20.10+, Podman 4+).
const APIVersion = "v1.41"

// APIError is a non-2xx daemon reply.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return fmt.Sprintf("docker: %d %s", e.Status, e.Message) }

// IsNotFound reports a 404 from the daemon.
func IsNotFound(err error) bool {
	var a *APIError
	return errors.As(err, &a) && a.Status == http.StatusNotFound
}

// Client talks to one daemon.
type Client struct {
	Host string // as resolved: unix:///path or tcp://host:port
	http *http.Client
	base string
}

// New builds a Client for host (unix:///path, /path, tcp://h:p or http://h:p). TLS endpoints are refused.
func New(host string) (*Client, error) {
	switch {
	case strings.HasPrefix(host, "/"):
		host = "unix://" + host
	case strings.HasPrefix(host, "http://"):
		host = "tcp://" + strings.TrimPrefix(host, "http://")
	}
	u, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("invalid docker host %q: %w", host, err)
	}
	tr := &http.Transport{DisableCompression: true, MaxIdleConnsPerHost: 4}
	c := &Client{Host: host}
	switch u.Scheme {
	case "unix":
		path := u.Path
		tr.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "unix", path)
		}
		c.base = "http://docker"
	case "tcp":
		c.base = "http://" + u.Host
	case "https":
		return nil, errors.New("TLS Docker endpoints are not supported yet; use a unix socket or plain tcp://")
	default:
		return nil, fmt.Errorf("unsupported docker host scheme %q", u.Scheme)
	}
	if os.Getenv("DOCKER_TLS_VERIFY") == "1" && u.Scheme == "tcp" {
		return nil, errors.New("DOCKER_TLS_VERIFY=1 is set but TLS Docker endpoints are not supported yet")
	}
	c.http = &http.Client{Transport: tr}
	return c, nil
}

// DetectHost picks the daemon endpoint: configured, $DOCKER_HOST, then the well-known sockets
// (Docker, rootless and system Podman, Docker Desktop, Colima). It returns the first candidate that
// exists plus every path tried, for the "no container runtime reachable" message.
func DetectHost(configured string, getenv func(string) string, exists func(string) bool, home string) (host string, tried []string) {
	var cands []string
	if configured != "" {
		cands = append(cands, configured)
	}
	if v := getenv("DOCKER_HOST"); v != "" {
		cands = append(cands, v)
	}
	cands = append(cands, "/var/run/docker.sock")
	if x := getenv("XDG_RUNTIME_DIR"); x != "" {
		cands = append(cands, x+"/podman/podman.sock")
	}
	cands = append(cands, "/run/podman/podman.sock")
	if home != "" {
		cands = append(cands, home+"/.docker/run/docker.sock", home+"/.colima/default/docker.sock")
	}
	for _, c := range cands {
		tried = append(tried, c)
		p := strings.TrimPrefix(c, "unix://")
		if strings.HasPrefix(c, "tcp://") || strings.HasPrefix(c, "http://") || strings.HasPrefix(c, "https://") || exists(p) {
			return c, tried
		}
	}
	return "", tried
}

func (c *Client) do(ctx context.Context, method, path string, q url.Values, body io.Reader, ctype string) (*http.Response, error) {
	u := c.base + "/" + APIVersion + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		defer res.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		var m struct{ Message string }
		if json.Unmarshal(b, &m) != nil || m.Message == "" {
			m.Message = strings.TrimSpace(string(b))
		}
		return nil, &APIError{Status: res.StatusCode, Message: m.Message}
	}
	return res, nil
}

func (c *Client) json(ctx context.Context, method, path string, q url.Values, in, out any) error {
	var body io.Reader
	ctype := ""
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body, ctype = bytes.NewReader(b), "application/json"
	}
	res, err := c.do(ctx, method, path, q, body, ctype)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if out == nil {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// Ping checks the daemon answers.
func (c *Client) Ping(ctx context.Context) error {
	res, err := c.do(ctx, http.MethodGet, "/_ping", nil, nil, "")
	if err != nil {
		return err
	}
	return res.Body.Close()
}

// Version is the subset of /version we use.
type Version struct {
	Version    string `json:"Version"`
	APIVersion string `json:"ApiVersion"`
	MinAPI     string `json:"MinAPIVersion"`
	OS         string `json:"Os"`
	Arch       string `json:"Arch"`
}

// Version returns daemon version info.
func (c *Client) Version(ctx context.Context) (v Version, err error) {
	err = c.json(ctx, http.MethodGet, "/version", nil, nil, &v)
	return
}

// Info is the subset of /info we use.
type Info struct {
	OSType       string `json:"OSType"`
	Architecture string `json:"Architecture"`
	Name         string `json:"Name"`
}

// Info returns daemon info.
func (c *Client) Info(ctx context.Context) (i Info, err error) {
	err = c.json(ctx, http.MethodGet, "/info", nil, nil, &i)
	return
}

// Check verifies the daemon is usable: reachable, API ≥ 1.41, Linux containers. It returns the
// normalised architecture label (amd64 / arm64 / …).
func (c *Client) Check(ctx context.Context) (arch string, err error) {
	if err = c.Ping(ctx); err != nil {
		return "", err
	}
	v, err := c.Version(ctx)
	if err != nil {
		return "", err
	}
	if !apiAtLeast(v.APIVersion, "1.41") {
		return "", fmt.Errorf("container runtime API %s is too old (need 1.41 or newer)", v.APIVersion)
	}
	i, err := c.Info(ctx)
	if err != nil {
		return "", err
	}
	if i.OSType != "" && i.OSType != "linux" {
		return "", fmt.Errorf("only Linux containers are supported (daemon reports %q)", i.OSType)
	}
	return normArch(i.Architecture, v.Arch), nil
}

func normArch(a, b string) string {
	for _, x := range []string{a, b} {
		switch strings.ToLower(x) {
		case "x86_64", "amd64":
			return "amd64"
		case "aarch64", "arm64":
			return "arm64"
		}
	}
	if a != "" {
		return strings.ToLower(a)
	}
	return strings.ToLower(b)
}

func apiAtLeast(have, want string) bool {
	var hm, hn, wm, wn int
	_, _ = fmt.Sscanf(have, "%d.%d", &hm, &hn)
	_, _ = fmt.Sscanf(want, "%d.%d", &wm, &wn)
	return hm > wm || (hm == wm && hn >= wn)
}

// ImageExists reports whether the image is present locally.
func (c *Client) ImageExists(ctx context.Context, ref string) (bool, error) {
	err := c.json(ctx, http.MethodGet, "/images/"+url.PathEscape(ref)+"/json", nil, nil, nil)
	if IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

// PullError carries the daemon's reason for a failed pull.
type PullError struct{ Msg string }

func (e *PullError) Error() string { return e.Msg }

// Denied reports an authorisation failure (private registry), not a missing image.
func (e *PullError) Denied() bool {
	m := strings.ToLower(e.Msg)
	return strings.Contains(m, "denied") || strings.Contains(m, "unauthorized") || strings.Contains(m, "authentication required")
}

// ImagePull pulls ref anonymously, reporting each progress line (status text) to progress.
func (c *Client) ImagePull(ctx context.Context, ref string, progress func(string)) error {
	name, tag := ref, ""
	if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") && !strings.Contains(ref[i:], "@") {
		name, tag = ref[:i], ref[i+1:]
	}
	if tag == "" && !strings.Contains(ref, "@") {
		tag = "latest"
	}
	q := url.Values{"fromImage": {name}}
	if tag != "" {
		q.Set("tag", tag)
	}
	res, err := c.do(ctx, http.MethodPost, "/images/create", q, nil, "")
	if err != nil {
		var a *APIError
		if errors.As(err, &a) {
			return &PullError{Msg: a.Message}
		}
		return err
	}
	defer res.Body.Close()
	dec := json.NewDecoder(res.Body)
	for {
		var m struct{ Status, ID, Error string }
		if err := dec.Decode(&m); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if m.Error != "" {
			return &PullError{Msg: m.Error}
		}
		if progress != nil && m.Status != "" {
			progress(strings.TrimSpace(m.ID + " " + m.Status))
		}
	}
}

// Labels used on every object we create.
type Labels map[string]string

// NetworkCreate creates an isolated bridge network.
func (c *Client) NetworkCreate(ctx context.Context, name string, labels Labels) (string, error) {
	var out struct{ Id string }
	err := c.json(ctx, http.MethodPost, "/networks/create", nil, map[string]any{"Name": name, "Driver": "bridge", "Labels": labels}, &out)
	return out.Id, err
}

// NetworkRemove removes a network (a missing one is not an error).
func (c *Client) NetworkRemove(ctx context.Context, id string) error {
	return ignore404(c.json(ctx, http.MethodDelete, "/networks/"+url.PathEscape(id), nil, nil, nil))
}

// VolumeCreate creates a named volume.
func (c *Client) VolumeCreate(ctx context.Context, name string, labels Labels) error {
	return c.json(ctx, http.MethodPost, "/volumes/create", nil, map[string]any{"Name": name, "Labels": labels}, nil)
}

// VolumeRemove removes a volume (missing is fine).
func (c *Client) VolumeRemove(ctx context.Context, name string) error {
	return ignore404(c.json(ctx, http.MethodDelete, "/volumes/"+url.PathEscape(name), url.Values{"force": {"true"}}, nil, nil))
}

func ignore404(err error) error {
	if IsNotFound(err) {
		return nil
	}
	return err
}

// ContainerSpec is what the executor asks for.
type ContainerSpec struct {
	Name       string
	Image      string
	Cmd        []string
	Env        []string
	WorkingDir string
	Labels     Labels
	Network    string
	Volume     string // named volume mounted at /workspace
	Memory     int64  // bytes; swap is set equal (no swap)
	NanoCPUs   int64
	PidsLimit  int64
	// Aliases are extra DNS names on Network (service containers are reachable by their name).
	Aliases []string
	// Health configures the container's native Docker healthcheck (nil keeps the image's own).
	Health *Health
}

// Health is a native Docker healthcheck.
type Health struct {
	Test     []string // the command, without "CMD"
	Interval time.Duration
	Timeout  time.Duration
	Retries  int
}

// ContainerCreate creates (does not start) a hardened container (M13 §7.4).
func (c *Client) ContainerCreate(ctx context.Context, s ContainerSpec) (string, error) {
	host := map[string]any{
		"Init":            true,
		"Privileged":      false,
		"SecurityOpt":     []string{"no-new-privileges"},
		"PidsLimit":       s.PidsLimit,
		"Memory":          s.Memory,
		"MemorySwap":      s.Memory,
		"NanoCpus":        s.NanoCPUs,
		"NetworkMode":     s.Network,
		"PublishAllPorts": false,
	}
	if s.Volume != "" {
		host["Binds"] = []string{s.Volume + ":/workspace"}
	}
	body := map[string]any{"Image": s.Image, "Cmd": s.Cmd, "Env": s.Env, "WorkingDir": s.WorkingDir, "Labels": s.Labels,
		"HostConfig": host, "Tty": false, "OpenStdin": false}
	if len(s.Aliases) > 0 {
		body["NetworkingConfig"] = map[string]any{"EndpointsConfig": map[string]any{s.Network: map[string]any{"Aliases": s.Aliases}}}
	}
	if h := s.Health; h != nil {
		body["Healthcheck"] = map[string]any{"Test": append([]string{"CMD"}, h.Test...), "Interval": int64(h.Interval), "Timeout": int64(h.Timeout), "Retries": h.Retries, "StartPeriod": 0}
	}
	var out struct{ Id string }
	err := c.json(ctx, http.MethodPost, "/containers/create", url.Values{"name": {s.Name}}, body, &out)
	return out.Id, err
}

// ContainerStart starts a created container.
func (c *Client) ContainerStart(ctx context.Context, id string) error {
	return c.json(ctx, http.MethodPost, "/containers/"+id+"/start", nil, nil, nil)
}

// ContainerStop sends SIGTERM and SIGKILLs after timeout.
func (c *Client) ContainerStop(ctx context.Context, id string, timeout time.Duration) error {
	return ignore404(c.json(ctx, http.MethodPost, "/containers/"+id+"/stop", url.Values{"t": {fmt.Sprint(int(timeout.Seconds()))}}, nil, nil))
}

// ContainerKill sends SIGKILL.
func (c *Client) ContainerKill(ctx context.Context, id string) error {
	return ignore404(c.json(ctx, http.MethodPost, "/containers/"+id+"/kill", nil, nil, nil))
}

// ContainerRemove force-removes a container and its anonymous volumes.
func (c *Client) ContainerRemove(ctx context.Context, id string) error {
	return ignore404(c.json(ctx, http.MethodDelete, "/containers/"+id, url.Values{"force": {"true"}, "v": {"true"}}, nil, nil))
}

// ContainerWait blocks until the container exits and returns its status code.
func (c *Client) ContainerWait(ctx context.Context, id string) (int, error) {
	var out struct{ StatusCode int }
	err := c.json(ctx, http.MethodPost, "/containers/"+id+"/wait", url.Values{"condition": {"not-running"}}, nil, &out)
	return out.StatusCode, err
}

// Object is a listed managed object.
type Object struct {
	ID, Name string
	Labels   map[string]string
}

func labelFilter(labels ...string) url.Values {
	b, _ := json.Marshal(map[string][]string{"label": labels})
	return url.Values{"filters": {string(b)}}
}

// ContainerList lists containers (running or not) carrying all labels (key=value).
func (c *Client) ContainerList(ctx context.Context, labels ...string) ([]Object, error) {
	q := labelFilter(labels...)
	q.Set("all", "true")
	var out []struct {
		Id     string
		Names  []string
		Labels map[string]string
	}
	if err := c.json(ctx, http.MethodGet, "/containers/json", q, nil, &out); err != nil {
		return nil, err
	}
	var objs []Object
	for _, o := range out {
		n := ""
		if len(o.Names) > 0 {
			n = strings.TrimPrefix(o.Names[0], "/")
		}
		objs = append(objs, Object{ID: o.Id, Name: n, Labels: o.Labels})
	}
	return objs, nil
}

// NetworkList lists networks carrying all labels.
func (c *Client) NetworkList(ctx context.Context, labels ...string) ([]Object, error) {
	var out []struct {
		Id, Name string
		Labels   map[string]string
	}
	if err := c.json(ctx, http.MethodGet, "/networks", labelFilter(labels...), nil, &out); err != nil {
		return nil, err
	}
	var objs []Object
	for _, o := range out {
		objs = append(objs, Object{ID: o.Id, Name: o.Name, Labels: o.Labels})
	}
	return objs, nil
}

// VolumeList lists volumes carrying all labels.
func (c *Client) VolumeList(ctx context.Context, labels ...string) ([]Object, error) {
	var out struct {
		Volumes []struct {
			Name   string
			Labels map[string]string
		}
	}
	if err := c.json(ctx, http.MethodGet, "/volumes", labelFilter(labels...), nil, &out); err != nil {
		return nil, err
	}
	var objs []Object
	for _, o := range out.Volumes {
		objs = append(objs, Object{ID: o.Name, Name: o.Name, Labels: o.Labels})
	}
	return objs, nil
}

// PutArchive extracts a tar stream into path inside the container (created or running).
func (c *Client) PutArchive(ctx context.Context, id, path string, tar io.Reader) error {
	res, err := c.do(ctx, http.MethodPut, "/containers/"+id+"/archive", url.Values{"path": {path}}, tar, "application/x-tar")
	if err != nil {
		return err
	}
	return res.Body.Close()
}

// GetArchive streams the tar of a container path (file or directory); ci.ErrNoPath if it does not exist.
func (c *Client) GetArchive(ctx context.Context, id, path string) (io.ReadCloser, error) {
	res, err := c.do(ctx, http.MethodGet, "/containers/"+id+"/archive", url.Values{"path": {path}}, nil, "")
	if IsNotFound(err) {
		return nil, ci.ErrNoPath
	}
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

// ExecSpec describes one command.
type ExecSpec struct {
	Cmd        []string
	Env        []string
	WorkingDir string
}

// ExecCreate prepares an exec and returns its id.
func (c *Client) ExecCreate(ctx context.Context, container string, s ExecSpec) (string, error) {
	var out struct{ Id string }
	err := c.json(ctx, http.MethodPost, "/containers/"+container+"/exec", nil, map[string]any{
		"AttachStdout": true, "AttachStderr": true, "Tty": false, "Cmd": s.Cmd, "Env": s.Env, "WorkingDir": s.WorkingDir}, &out)
	return out.Id, err
}

// ExecStart runs the exec and demultiplexes its output into stdout and stderr until it ends.
func (c *Client) ExecStart(ctx context.Context, id string, stdout, stderr io.Writer) error {
	res, err := c.do(ctx, http.MethodPost, "/exec/"+id+"/start", nil, strings.NewReader(`{"Detach":false,"Tty":false}`), "application/json")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return Demux(res.Body, stdout, stderr)
}

// ExecInspect returns whether the exec still runs and its exit code.
func (c *Client) ExecInspect(ctx context.Context, id string) (running bool, exit int, err error) {
	var out struct {
		Running  bool
		ExitCode int
	}
	err = c.json(ctx, http.MethodGet, "/exec/"+id+"/json", nil, nil, &out)
	return out.Running, out.ExitCode, err
}

// Demux splits Docker's multiplexed stream (8-byte header: stream, 0,0,0, big-endian length).
func Demux(r io.Reader, stdout, stderr io.Writer) error {
	var h [8]byte
	for {
		if _, err := io.ReadFull(r, h[:]); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return nil
			}
			return err
		}
		n := int64(binary.BigEndian.Uint32(h[4:]))
		w := io.Writer(io.Discard)
		switch h[0] {
		case 1:
			w = stdout
		case 2:
			w = stderr
		}
		if _, err := io.CopyN(w, r, n); err != nil {
			return err
		}
	}
}

// ContainerInspect returns the raw inspect document (used by tests to verify hardening flags).
func (c *Client) ContainerInspect(ctx context.Context, id string) (map[string]any, error) {
	var out map[string]any
	err := c.json(ctx, http.MethodGet, "/containers/"+id+"/json", nil, nil, &out)
	return out, err
}

// ContainerState is the part of an inspect document the executor polls.
type ContainerState struct {
	Running  bool
	Status   string // created|running|exited|...
	ExitCode int
	Health   string // "", starting, healthy or unhealthy ("" = no healthcheck)
}

// State inspects a container.
func (c *Client) State(ctx context.Context, id string) (ContainerState, error) {
	doc, err := c.ContainerInspect(ctx, id)
	if err != nil {
		return ContainerState{}, err
	}
	var st ContainerState
	m, _ := doc["State"].(map[string]any)
	st.Running, _ = m["Running"].(bool)
	st.Status, _ = m["Status"].(string)
	if f, ok := m["ExitCode"].(float64); ok {
		st.ExitCode = int(f)
	}
	if h, ok := m["Health"].(map[string]any); ok {
		st.Health, _ = h["Status"].(string)
	}
	return st, nil
}

// ContainerLogs returns the last tail lines of a (non-TTY) container's stdout and stderr, interleaved as logged.
func (c *Client) ContainerLogs(ctx context.Context, id string, tail int) (string, error) {
	res, err := c.do(ctx, http.MethodGet, "/containers/"+id+"/logs", url.Values{"stdout": {"1"}, "stderr": {"1"}, "tail": {fmt.Sprint(tail)}}, nil, "")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var buf strings.Builder
	if err := Demux(res.Body, &buf, &buf); err != nil {
		return buf.String(), err
	}
	return buf.String(), nil
}
