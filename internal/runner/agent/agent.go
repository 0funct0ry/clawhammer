// Package agent is the embedded Runner: it claims Jobs from the scheduler through the Runner
// protocol (in-process, no HTTP) and executes them in containers (M13 §7.2).
package agent

import (
	"context"
	"errors"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/runner/ci"
	"github.com/0funct0ry/clawhammer/internal/runner/executor/shell"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/runner/executor/docker"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Executor runs claimed Jobs; the Docker executor implements it.
type Executor interface {
	Run(ctx context.Context, p *proto.JobPayload, sink docker.Sink) proto.Result
	Sweep(ctx context.Context, active func(jobID string) bool) (int, error)
}

// Config is the embedded Runner's configuration.
type Config struct {
	// Kind is "embedded" (default) or "standalone"; Name is the Runner's name in Runner listings.
	Kind, Name  string
	Enabled     bool
	Concurrency int
	Executor    string // docker (shell arrives in M14)
	DockerHost  string
	AllowShell  bool
	Labels      []string
	Version     string
	DataDir     string
	ServerURL   string // public URL
	CloneBase   string // loopback URL used for checkout
	InstanceID  string
	CPUs        float64
	Memory      int64
	MaxCPUs     float64
	MaxMemory   int64
	// Storage receives Artifacts and caches (nil disables them).
	Storage ci.Storage
	// ServiceMemory caps each service container; ServiceWait caps readiness per service (zero = defaults).
	ServiceMemory int64
	ServiceWait   time.Duration
}

// Agent is the embedded Runner.
type Agent struct {
	Cfg    Config
	Server proto.Server
	Store  *store.Store
	Log    *slog.Logger
	// Connect finds and checks the container runtime; the default detects Docker or Podman.
	Connect func(ctx context.Context) (ex Executor, arch string, err error)
	// JobStorage, when set, provides each Job's Artifact and cache storage (the standalone Runner's
	// HTTP storage); otherwise executors use Config.Storage.
	JobStorage func(jobID string) ci.Storage
	// Intervals (overridable in tests).
	Heartbeat, Recheck, SweepEvery, ClaimWait time.Duration

	mu      sync.Mutex // guards id, status, detail, exec
	id      string
	ready   atomic.Bool
	wg      sync.WaitGroup
	workers sync.Once
	status  string
	detail  string
	exec    Executor
	active  sync.Map // job id → struct{}
}

// Wait blocks until every Job goroutine has finished (call after cancelling Start's context).
func (a *Agent) Wait() { a.wg.Wait() }

func (a *Agent) logger() *slog.Logger {
	if a.Log != nil {
		return a.Log
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func (a *Agent) dur(d, def time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return def
}

// DefaultConnect detects the container runtime from configuration, $DOCKER_HOST and the well-known sockets.
func (a *Agent) defaultConnect(ctx context.Context) (Executor, string, error) {
	home, _ := os.UserHomeDir()
	exists := func(p string) bool { _, err := os.Stat(p); return err == nil }
	host, tried := docker.DetectHost(a.Cfg.DockerHost, os.Getenv, exists, home)
	if host == "" {
		return nil, "", fmt.Errorf("No container runtime reachable at %s", strings.Join(tried, ", "))
	}
	c, err := docker.New(host)
	if err != nil {
		return nil, "", err
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	arch, err := c.Check(cctx)
	if err != nil {
		return nil, "", fmt.Errorf("No container runtime reachable at %s: %v", host, err)
	}
	dx := &docker.Executor{C: c, Cfg: docker.Config{InstanceID: a.Cfg.InstanceID, ServerURL: a.Cfg.ServerURL, TmpDir: a.Cfg.DataDir + "/runner/tmp",
		DefaultCPUs: nz(a.Cfg.CPUs, 1), DefaultMem: nz64(a.Cfg.Memory, 768<<20), MaxCPUs: a.Cfg.MaxCPUs, MaxMem: a.Cfg.MaxMemory, Storage: a.Cfg.Storage, ServiceMemory: a.Cfg.ServiceMemory, ServiceWait: a.Cfg.ServiceWait}}
	if !a.Cfg.AllowShell {
		return dx, arch, nil
	}
	sx, err := a.newShell()
	if err != nil {
		return nil, "", err
	}
	return router{container: dx, shell: sx}, arch, nil
}

func (a *Agent) newShell() (*shell.Executor, error) {
	return shell.New(shell.Config{AllowShell: a.Cfg.AllowShell, WorkDir: a.Cfg.DataDir + "/runner/work", ServerURL: a.Cfg.ServerURL, Storage: a.Cfg.Storage})
}

// shellConnect builds the shell-only executor: nothing to detect, so the Runner is online at once.
func (a *Agent) shellConnect(context.Context) (Executor, string, error) {
	sx, err := a.newShell()
	if err != nil {
		return nil, "", err
	}
	return sx, runtime.GOARCH, nil
}

func nz(v, d float64) float64 {
	if v > 0 {
		return v
	}
	return d
}
func nz64(v, d int64) int64 {
	if v > 0 {
		return v
	}
	return d
}

func (a *Agent) register(ctx context.Context, status, detail, arch string) error {
	labels := append([]string(nil), a.Cfg.Labels...)
	if arch != "" {
		labels = appendUnique(labels, arch)
	}
	exec := a.Cfg.Executor
	if exec == "" {
		exec = "docker"
	}
	kind, name := a.Cfg.Kind, a.Cfg.Name
	if kind == "" {
		kind = "embedded"
	}
	if name == "" {
		name = kind
	}
	id, err := a.Server.Register(ctx, proto.RunnerInfo{Name: name, Kind: kind, Executor: exec, Labels: labels, Version: a.Cfg.Version,
		OS: runtime.GOOS, Arch: arch, MaxConcurrency: a.Cfg.Concurrency, AllowShell: a.Cfg.AllowShell, Status: status, StatusDetail: detail})
	if err == nil {
		a.mu.Lock()
		a.id, a.status, a.detail = id, status, detail
		a.mu.Unlock()
		// A remote Runner reports its state with its polls; while it cannot poll (no container
		// runtime) it reports on its own.
		if rep, ok := a.Server.(interface{ ReportStatus(context.Context) error }); ok {
			_ = rep.ReportStatus(ctx)
		}
	}
	return err
}

func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

// Start registers the Runner and runs until ctx ends. It never fails the server: with no container
// runtime the Runner is `unavailable` and Jobs stay queued.
func (a *Agent) Start(ctx context.Context) {
	if a.Cfg.Concurrency < 1 {
		a.Cfg.Concurrency = 1
	}
	if !a.Cfg.Enabled {
		_ = a.register(ctx, store.RunnerDisabled, "the embedded Runner is disabled (runner.embedded.enabled = false)", "")
		return
	}
	if a.Cfg.Executor == "shell" && !a.Cfg.AllowShell {
		_ = a.register(ctx, store.RunnerUnavailable, shell.ErrNotAllowed.Error(), "")
		return
	}
	connect := a.Connect
	if connect == nil {
		connect = a.defaultConnect
		if a.Cfg.Executor == "shell" {
			connect = a.shellConnect
		}
	}
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		recheck := time.NewTicker(a.dur(a.Recheck, 15*time.Second))
		defer recheck.Stop()
		sweep := time.NewTicker(a.dur(a.SweepEvery, 10*time.Minute))
		defer sweep.Stop()
		for {
			a.check(ctx, connect)
			select {
			case <-ctx.Done():
				return
			case <-recheck.C:
			case <-sweep.C:
				a.sweep(ctx)
			}
		}
	}()
}

func (a *Agent) check(ctx context.Context, connect func(context.Context) (Executor, string, error)) {
	ex, arch, err := connect(ctx)
	if err != nil {
		a.mu.Lock()
		changed := a.status != store.RunnerUnavailable || a.detail != err.Error()
		a.mu.Unlock()
		if changed {
			a.logger().Warn("embedded Runner unavailable", "detail", err.Error())
		}
		a.ready.Store(false)
		_ = a.register(ctx, store.RunnerUnavailable, err.Error(), "")
		return
	}
	a.mu.Lock()
	first := a.exec == nil
	a.exec = ex
	online := a.status == store.RunnerOnline
	a.mu.Unlock()
	if !online {
		if err := a.register(ctx, store.RunnerOnline, "", arch); err != nil {
			a.logger().Error("registering the embedded Runner failed", "err", err)
			return
		}
	}
	a.ready.Store(true)
	if first {
		a.sweep(ctx)
	}
	a.workers.Do(func() {
		for i := 0; i < a.Cfg.Concurrency; i++ {
			a.wg.Add(1)
			go a.worker(ctx)
		}
	})
}

func (a *Agent) sweep(ctx context.Context) {
	ex, _ := a.current()
	if ex == nil {
		return
	}
	live := map[string]bool{}
	if a.Store != nil {
		jobs, err := a.Store.Q().ActiveJobs(ctx)
		if err != nil {
			return
		}
		for _, j := range jobs {
			live[j.ID] = true
		}
	} else { // a remote Runner knows only the Jobs it is running itself
		a.active.Range(func(k, _ any) bool { live[k.(string)] = true; return true })
	}
	if n, err := ex.Sweep(ctx, func(id string) bool { return live[id] }); err == nil && n > 0 {
		a.logger().Info("removed stale container objects", "count", n)
	}
}

func (a *Agent) worker(ctx context.Context) {
	defer a.wg.Done()
	for ctx.Err() == nil {
		if !a.ready.Load() {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			continue
		}
		_, id := a.current()
		p, err := a.Server.Claim(ctx, id, a.dur(a.ClaimWait, 5*time.Second))
		if err != nil {
			if ctx.Err() == nil {
				a.logger().Error("claim failed", "err", err)
				select {
				case <-ctx.Done():
				case <-time.After(2 * time.Second):
				}
			}
			continue
		}
		if p != nil {
			a.runJob(ctx, p)
		}
	}
}

type sink struct {
	a *Agent
	p *proto.JobPayload
}

func (s sink) Line(step int, stream, text string) {
	_ = s.a.Server.AppendLogs(context.Background(), s.p.JobID, s.p.Attempt, []proto.LogLine{{Step: step, Stream: stream, Text: text}})
}
func (s sink) Artifact(a proto.ArtifactReport) error {
	return s.a.Server.ReportArtifact(context.Background(), s.p.JobID, a)
}
func (s sink) Reports(files []proto.ReportFile) error {
	return s.a.Server.ReportFiles(context.Background(), s.p.JobID, files)
}
func (s sink) CacheCommit(c proto.CacheCommit) error {
	return s.a.Server.CommitCache(context.Background(), s.p.JobID, c)
}
func (s sink) CacheResults(rs []proto.CacheResult) {
	_ = s.a.Server.SetCacheResults(context.Background(), s.p.JobID, rs)
}

// Storage implements ci.StorageProvider: the Job's own storage on a remote Runner.
func (s sink) Storage() ci.Storage {
	if s.a.JobStorage == nil {
		return nil
	}
	return s.a.JobStorage(s.p.JobID)
}
func (s sink) Step(u proto.StepUpdate) { _ = s.a.Server.StepUpdate(context.Background(), s.p.JobID, u) }

func (a *Agent) runJob(ctx context.Context, p *proto.JobPayload) {
	a.active.Store(p.JobID, struct{}{})
	defer a.active.Delete(p.JobID)
	var timeout time.Duration
	if p.Timeout != "" {
		if d, err := model.ParseDuration(p.Timeout); err == nil {
			timeout = d.D
		}
	}
	bg := context.Background()
	if err := a.Server.Start(bg, p.JobID, timeout); err != nil {
		a.logger().Error("starting job failed", "job", p.JobID, "err", err)
		return
	}
	jctx, cancel := context.WithCancel(bg) // not derived from ctx: shutdown is handled below
	defer cancel()
	var userCancel atomic.Bool
	done := make(chan struct{})
	go func() { // heartbeats, and cancellation requested by users or the timeout
		t := time.NewTicker(a.dur(a.Heartbeat, 10*time.Second))
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				cancel() // server shutdown: stop containers, then requeue
				return
			case <-t.C:
				c, err := a.Server.Heartbeat(bg, p.JobID)
				var gone interface{ Gone() bool }
				if (err == nil && c) || (errors.As(err, &gone) && gone.Gone()) {
					// cancelled by a user, or the server no longer recognises this Runner or Job
					// (removed, or its Job requeued): stop working on it.
					userCancel.Store(true)
					cancel()
				}
			}
		}
	}()
	ex, _ := a.current()
	res := ex.Run(jctx, p, sink{a, p})
	close(done)
	if res.Conclusion == "cancelled" && ctx.Err() != nil && !userCancel.Load() {
		res = proto.Result{Conclusion: "failure", Infrastructure: true, Reason: "server shutdown"}
	}
	if err := a.Server.Complete(bg, p.JobID, res); err != nil {
		a.logger().Error("completing job failed", "job", p.JobID, "err", err)
	}
}

func (a *Agent) current() (Executor, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.exec, a.id
}
