package docker

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

// ServiceLogStep is the synthetic log section of service output (LogView "Service logs").
const ServiceLogStep = -2

type svcRef struct{ name, id string }

func (e *Executor) svcMemory() int64 {
	if e.Cfg.ServiceMemory > 0 {
		return e.Cfg.ServiceMemory
	}
	return 512 << 20
}

func (e *Executor) svcWait() time.Duration {
	if e.Cfg.ServiceWait > 0 {
		return e.Cfg.ServiceWait
	}
	return 120 * time.Second
}

func (e *Executor) svcSettle() time.Duration {
	if e.Cfg.ServiceSettle > 0 {
		return e.Cfg.ServiceSettle
	}
	return time.Second
}

func (e *Executor) svcPoll() time.Duration {
	if e.Cfg.ServicePoll > 0 {
		return e.Cfg.ServicePoll
	}
	return 500 * time.Millisecond
}

// startServices starts every sidecar concurrently on the Job network and waits until each is
// ready. refs receives each created container as soon as it exists (for cleanup and log dumps).
// On failure it dumps the services' last log lines and returns the Job's result.
func (e *Executor) startServices(ctx context.Context, p *proto.JobPayload, network string, lab Labels, say func(string, ...any), sink Sink, mu *sync.Mutex, refs *[]svcRef) (proto.Result, bool) {
	type outcome struct {
		res proto.Result
		bad bool
	}
	outs := make([]outcome, len(p.Services))
	var wg sync.WaitGroup
	for i, sv := range p.Services {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, bad := e.startOne(ctx, p, sv, network, lab, say, mu, refs)
			outs[i] = outcome{res, bad}
		}()
	}
	wg.Wait()
	for _, o := range outs {
		if o.bad {
			if ctx.Err() == nil {
				e.dumpServiceLogs(refs, mu, sink)
			}
			return o.res, true
		}
	}
	return proto.Result{}, false
}

func (e *Executor) startOne(ctx context.Context, p *proto.JobPayload, sv proto.ServiceSpec, network string, lab Labels, say func(string, ...any), mu *sync.Mutex, refs *[]svcRef) (proto.Result, bool) {
	cancelled := func() (proto.Result, bool) { return proto.Result{Conclusion: "cancelled", Reason: "cancelled"}, true }
	fail := func(f string, a ...any) (proto.Result, bool) {
		return proto.Result{Conclusion: "failure", Reason: fmt.Sprintf("service %q ", sv.Name) + fmt.Sprintf(f, a...)}, true
	}
	say("starting service %s (%s)", sv.Name, sv.Image)
	if r, bad := e.pull(ctx, sv.Image, say); bad {
		if ctx.Err() != nil {
			return cancelled()
		}
		return r, true
	}
	var env []string
	for k, v := range sv.Env {
		env = append(env, k+"="+v)
	}
	sort.Strings(env)
	spec := ContainerSpec{Name: "cwh-svc-" + p.JobID + "-" + sv.Name, Image: sv.Image, Cmd: sv.Command, Env: env, Labels: lab, Network: network,
		Aliases: []string{sv.Name}, Memory: e.svcMemory(), PidsLimit: 1024}
	if h := sv.Healthcheck; h != nil && len(h.Command) > 0 {
		interval, retries := 5*time.Second, 10
		if d, err := model.ParseDuration(h.Interval); err == nil && d.D > 0 {
			interval = d.D
		}
		if h.Retries > 0 {
			retries = h.Retries
		}
		spec.Health = &Health{Test: h.Command, Interval: interval, Timeout: 5 * time.Second, Retries: retries}
	}
	id, err := e.C.ContainerCreate(ctx, spec)
	if err != nil {
		if ctx.Err() != nil {
			return cancelled()
		}
		return infra(fmt.Sprintf("creating service %s: %v", sv.Name, err)), true
	}
	mu.Lock()
	*refs = append(*refs, svcRef{sv.Name, id})
	mu.Unlock()
	if err := e.C.ContainerStart(ctx, id); err != nil {
		if ctx.Err() != nil {
			return cancelled()
		}
		return infra(fmt.Sprintf("starting service %s: %v", sv.Name, err)), true
	}
	deadline := time.Now().Add(e.svcWait())
	var runningSince time.Time
	for {
		st, err := e.C.State(ctx, id)
		if err != nil {
			if ctx.Err() != nil {
				return cancelled()
			}
			return infra(fmt.Sprintf("inspecting service %s: %v", sv.Name, err)), true
		}
		if !st.Running && st.Status != "created" && st.Status != "" {
			return fail("exited with code %d before it was ready", st.ExitCode)
		}
		switch st.Health {
		case "healthy":
			say("service %s is healthy", sv.Name)
			return proto.Result{}, false
		case "unhealthy":
			return fail("is unhealthy")
		case "":
			if st.Running {
				if runningSince.IsZero() {
					runningSince = time.Now()
				}
				if time.Since(runningSince) >= e.svcSettle() {
					say("service %s is running", sv.Name)
					return proto.Result{}, false
				}
			}
		}
		if time.Now().After(deadline) {
			return fail("was not ready after %s", e.svcWait().Round(time.Second))
		}
		select {
		case <-ctx.Done():
			return cancelled()
		case <-time.After(e.svcPoll()):
		}
	}
}

// dumpServiceLogs writes the last 100 lines of every service to the "Service logs" section.
func (e *Executor) dumpServiceLogs(refs *[]svcRef, mu *sync.Mutex, sink Sink) {
	mu.Lock()
	list := append([]svcRef(nil), *refs...)
	mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	sort.Slice(list, func(i, j int) bool { return list[i].name < list[j].name })
	for _, s := range list {
		out, err := e.C.ContainerLogs(ctx, s.id, 100)
		if err != nil {
			sink.Line(ServiceLogStep, "stderr", fmt.Sprintf("[%s] could not read logs: %v", s.name, err))
			continue
		}
		for _, ln := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
			if ln != "" {
				sink.Line(ServiceLogStep, "stdout", fmt.Sprintf("[%s] %s", s.name, ln))
			}
		}
	}
}
