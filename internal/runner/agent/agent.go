// Package agent is the embedded Runner: it claims Jobs from the scheduler through the Runner
// protocol (in-process, no HTTP) and executes them in containers (M13 §7.2).
package agent

import (
	"context"
	"fmt"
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
}

// Agent is the embedded Runner.
type Agent struct {
	Cfg    Config
	Server proto.Server
	Store  *store.Store
	Log    *slog.Logger
	// Connect finds and checks the container runtime; the default detects Docker or Podman.
	Connect func(ctx context.Context) (ex Executor, arch string, err error)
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
	return &docker.Executor{C: c, Cfg: docker.Config{InstanceID: a.Cfg.InstanceID, ServerURL: a.Cfg.ServerURL, TmpDir: a.Cfg.DataDir + "/runner/tmp",
		DefaultCPUs: nz(a.Cfg.CPUs, 1), DefaultMem: nz64(a.Cfg.Memory, 768<<20), MaxCPUs: a.Cfg.MaxCPUs, MaxMem: a.Cfg.MaxMemory}}, arch, nil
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
	id, err := a.Server.Register(ctx, proto.RunnerInfo{Name: "embedded", Kind: "embedded", Executor: "docker", Labels: labels, Version: a.Cfg.Version,
		OS: runtime.GOOS, Arch: arch, MaxConcurrency: a.Cfg.Concurrency, AllowShell: a.Cfg.AllowShell, Status: status, StatusDetail: detail})
	if err == nil {
		a.mu.Lock()
		a.id, a.status, a.detail = id, status, detail
		a.mu.Unlock()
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
	if a.Cfg.Executor != "" && a.Cfg.Executor != "docker" {
		_ = a.register(ctx, store.RunnerUnavailable, fmt.Sprintf("the %s executor is not available yet (arrives in a later release)", a.Cfg.Executor), "")
		return
	}
	connect := a.Connect
	if connect == nil {
		connect = a.defaultConnect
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
	if ex == nil || a.Store == nil {
		return
	}
	jobs, err := a.Store.Q().ActiveJobs(ctx)
	if err != nil {
		return
	}
	live := map[string]bool{}
	for _, j := range jobs {
		live[j.ID] = true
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
				if c, err := a.Server.Heartbeat(bg, p.JobID); err == nil && c {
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
