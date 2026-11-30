// Package standalone is the `clawhammer runner` command's implementation: registering a Runner with
// a server, keeping its runner.toml, and running the claim loop with reconnect backoff and
// graceful shutdown. The Runner is the same agent as the embedded one, speaking HTTP.
package standalone

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/0funct0ry/clawhammer/internal/runner/agent"
	"github.com/0funct0ry/clawhammer/internal/runner/httpclient"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

// Config is runner.toml.
type Config struct {
	URL         string   `toml:"url"`
	RunnerToken string   `toml:"runner_token"`
	ID          string   `toml:"id"`
	Name        string   `toml:"name"`
	Labels      []string `toml:"labels,omitempty"`
	Executor    string   `toml:"executor,omitempty"`
	DockerHost  string   `toml:"docker_host,omitempty"`
	// AllowShell is only ever read from this file: there is deliberately no flag for it.
	AllowShell  bool   `toml:"allow_shell,omitempty"`
	Concurrency int    `toml:"concurrency,omitempty"`
	WorkDir     string `toml:"work_dir,omitempty"`
}

// DefaultPath is $XDG_CONFIG_HOME/clawhammer/runner.toml (~/.config when unset or relative).
func DefaultPath() (string, error) {
	if x := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(x) {
		return filepath.Join(x, "clawhammer", "runner.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "clawhammer", "runner.toml"), nil
}

// Load reads runner.toml.
func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("no Runner is registered here (%s not found): run `clawhammer runner register` first", path)
		}
		return nil, err
	}
	var c Config
	if err := toml.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if c.URL == "" || c.RunnerToken == "" || c.ID == "" {
		return nil, fmt.Errorf("%s is incomplete: url, runner_token and id are required", path)
	}
	return &c, nil
}

const header = `# clawhammer Runner configuration. Keep this file private: runner_token authenticates this Runner.
`

const optional = `
# Optional settings (uncomment to change):
# executor    = "docker"    # or "shell" (needs allow_shell = true)
# docker_host = ""          # e.g. "unix:///run/podman/podman.sock"; auto-detected when empty
# allow_shell = false       # Jobs with "executor: shell" run on THIS host without a Sandbox
# concurrency = 1
# work_dir    = ""          # default: <config dir>/work
`

// DetectedLabels are the labels every Runner gets for free: its OS and architecture.
func DetectedLabels() []string { return []string{runtime.GOOS, runtime.GOARCH} }

// MergeLabels returns detected ∪ configured ∪ flags without duplicates, in that order.
func MergeLabels(groups ...[]string) []string {
	seen := map[string]bool{}
	var out []string
	for _, g := range groups {
		for _, l := range g {
			if l = strings.TrimSpace(l); l != "" && !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
	}
	return out
}

// RegisterOptions are the `runner register` inputs.
type RegisterOptions struct {
	URL, Token, Name string
	Labels           []string
	Version          string
	// ConfigPath overrides DefaultPath.
	ConfigPath string
}

// Register exchanges the registration token for a Runner token and writes runner.toml (mode 0600).
// It fails when a config already exists, and never starts anything.
func Register(ctx context.Context, o RegisterOptions, w io.Writer) error {
	path := o.ConfigPath
	if path == "" {
		p, err := DefaultPath()
		if err != nil {
			return err
		}
		path = p
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists: this machine already has a Runner registered. Remove the file (and the Runner in the server) to register again", path)
	}
	u, err := url.Parse(o.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("--url must be an http(s) URL, got %q", o.URL)
	}
	if u.Scheme == "http" {
		fmt.Fprintln(w, "warning: the server URL is plain HTTP; Secrets reach this Runner over it. Use https outside a trusted network.")
	}
	name := o.Name
	if name == "" {
		name, _ = os.Hostname()
	}
	labels := MergeLabels(DetectedLabels(), o.Labels)
	reg, err := httpclient.Register(ctx, o.URL, httpclient.RegisterRequest{Token: o.Token, Name: name, Labels: labels, Version: o.Version, OS: runtime.GOOS, Arch: runtime.GOARCH,
		MaxConcurrency: 1, Executor: "docker"})
	if err != nil {
		return err
	}
	cfg := Config{URL: strings.TrimRight(o.URL, "/"), RunnerToken: reg.RunnerToken, ID: reg.RunnerID, Name: reg.Name, Labels: o.Labels}
	b, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(header + string(b) + optional); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Fprintf(w, "Registered Runner %q (%s scope).\nConfig written to %s\nStart it with: clawhammer runner start\n", reg.Name, reg.Scope, path)
	return nil
}

// StartOptions are the `runner start` inputs.
type StartOptions struct {
	ConfigPath  string
	Concurrency int      // 0 = from the config file
	Labels      []string // added to the detected and configured labels
	Version     string
	Log         func(msg string)
	// Sleep replaces the backoff wait (tests).
	Sleep func(ctx context.Context, d time.Duration)
}

// Backoff is the reconnect delay: 1 s doubling to 60 s, with up to 25% jitter.
func Backoff(attempt int) time.Duration {
	d := time.Second << min(attempt, 6)
	if d > 60*time.Second {
		d = 60 * time.Second
	}
	return d + time.Duration(rand.Int64N(int64(d)/4+1))
}

// reconnecting wraps the HTTP client so that failed claims back off, and a rejected token (the
// Runner was removed) ends the Runner instead of retrying forever.
type reconnecting struct {
	*httpclient.Client
	mu      sync.Mutex
	fails   int
	denied  int
	sleep   func(ctx context.Context, d time.Duration)
	onFatal func(error)
	log     func(string)
}

func (r *reconnecting) Claim(ctx context.Context, id string, wait time.Duration) (*proto.JobPayload, error) {
	p, err := r.Client.Claim(ctx, id, wait)
	r.mu.Lock()
	defer r.mu.Unlock()
	if err == nil {
		if r.fails > 0 {
			r.log("reconnected to the server")
		}
		r.fails, r.denied = 0, 0
		return p, nil
	}
	var es *httpclient.ErrorStatus
	if errors.As(err, &es) && es.Gone() {
		if r.denied++; r.denied >= 3 {
			r.onFatal(fmt.Errorf("the server rejected this Runner's token (%s): the Runner was probably removed; register it again", es.Message))
		}
	}
	d := Backoff(r.fails)
	r.fails++
	if r.fails == 1 || r.fails%5 == 0 {
		r.log(fmt.Sprintf("cannot claim Jobs (%v); retrying in %s", err, d.Round(time.Second)))
	}
	r.mu.Unlock()
	r.sleep(ctx, d)
	r.mu.Lock()
	return nil, err
}

func sleepCtx(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// Start runs the claim loop until SIGINT or SIGTERM: the first signal stops claiming and cancels
// running Jobs (the server requeues them), the second exits at once.
func Start(parent context.Context, o StartOptions, w io.Writer) error {
	path := o.ConfigPath
	if path == "" {
		p, err := DefaultPath()
		if err != nil {
			return err
		}
		path = p
	}
	cfg, err := Load(path)
	if err != nil {
		return err
	}
	logf := o.Log
	if logf == nil {
		logf = func(m string) { fmt.Fprintln(w, m) }
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)
	go func() {
		<-sig
		logf("stopping: no new Jobs will be claimed; running Jobs are cancelled and requeued (signal again to exit now)")
		cancel()
		<-sig
		os.Exit(130)
	}()

	a, fatal := Build(cfg, o, cancel, logf)
	a.Start(ctx)
	<-ctx.Done()
	a.Wait()
	select {
	case err := <-fatal:
		return err
	default:
		return nil
	}
}

// Build assembles the agent for a loaded config (exported for tests).
func Build(cfg *Config, o StartOptions, cancel context.CancelFunc, logf func(string)) (*agent.Agent, <-chan error) {
	conc := cfg.Concurrency
	if o.Concurrency > 0 {
		conc = o.Concurrency
	}
	if conc < 1 {
		conc = 1
	}
	work := cfg.WorkDir
	if work == "" {
		if p, err := DefaultPath(); err == nil {
			work = filepath.Join(filepath.Dir(p), "work")
		}
	}
	client := httpclient.New(cfg.URL, cfg.RunnerToken, cfg.ID)
	fatal := make(chan error, 1)
	sleep := o.Sleep
	if sleep == nil {
		sleep = sleepCtx
	}
	srv := &reconnecting{Client: client, sleep: sleep, log: logf, onFatal: func(err error) {
		select {
		case fatal <- err:
		default:
		}
		cancel()
	}}
	exec := cfg.Executor
	if exec == "" {
		exec = "docker"
	}
	a := &agent.Agent{
		Server:     srv,
		JobStorage: client.JobStorage,
		Cfg: agent.Config{Kind: "standalone", Name: cfg.Name, Enabled: true, Concurrency: conc, Executor: exec, DockerHost: cfg.DockerHost, AllowShell: cfg.AllowShell,
			Labels: MergeLabels(DetectedLabels(), cfg.Labels, o.Labels), Version: o.Version, DataDir: work, ServerURL: cfg.URL, InstanceID: cfg.ID},
	}
	return a, fatal
}
