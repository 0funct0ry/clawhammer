//go:build docker

package docker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

// Real-daemon tests: go test -tags docker ./internal/runner/executor/docker
// They need a reachable Docker or Podman daemon and pull alpine:3.20.

func realExec(t *testing.T) (*Executor, *Client) {
	t.Helper()
	home, _ := os.UserHomeDir()
	host, tried := DetectHost("", os.Getenv, func(p string) bool { _, err := os.Stat(p); return err == nil }, home)
	if host == "" {
		t.Skipf("no container runtime at %v", tried)
	}
	c, err := New(host)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Check(context.Background()); err != nil {
		t.Skipf("runtime unusable: %v", err)
	}
	e := &Executor{C: c, Cfg: Config{InstanceID: "test-" + t.Name(), ServerURL: "http://x", TmpDir: t.TempDir(), DefaultCPUs: 1, DefaultMem: 256 << 20}}
	e.Checkout = func(_ context.Context, o client.CheckoutOptions) error {
		if err := os.MkdirAll(o.Dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(o.Dir, "main.go"), []byte("package main"), 0o644); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(o.Dir, "run.sh"), []byte("#!/bin/sh\necho ran\n"), 0o755)
	}
	return e, c
}

func realPayload(id string, steps ...proto.StepSpec) *proto.JobPayload {
	for i := range steps {
		steps[i].Idx = i
	}
	return &proto.JobPayload{JobID: id, RunID: "R", RunNumber: 1, Attempt: 1, JobKey: "j", RepoOwner: "o", RepoName: "r", SHA: "abcdef1234", Image: "alpine:3.20",
		Steps: steps, Context: map[string]any{"git": map[string]any{"event": "push", "actor": "t", "branch": "main"}}}
}

func TestRealJobRunsAndCleansUp(t *testing.T) {
	e, c := realExec(t)
	sk := &sink{}
	res := e.Run(context.Background(), realPayload("real1",
		proto.StepSpec{Name: "workspace", Run: "test -f main.go && ./run.sh && touch newfile && test \"$CLAWHAMMER_WORKSPACE\" = /workspace"},
		proto.StepSpec{Name: "fail", Run: "echo boom >&2; exit 3"},
	), sk)
	if res.Conclusion != "failure" || res.Infrastructure {
		t.Fatalf("%+v\n%v", res, sk.lines)
	}
	if !sk.has("stdout:ran") || !sk.has("stderr:boom") || sk.concl(0) != "success" || sk.concl(1) != "failure" {
		t.Fatalf("%v %v", sk.lines, sk.steps)
	}
	objs, _ := c.ContainerList(context.Background(), LabelJob+"=real1")
	nets, _ := c.NetworkList(context.Background(), LabelJob+"=real1")
	vols, _ := c.VolumeList(context.Background(), LabelJob+"=real1")
	if len(objs)+len(nets)+len(vols) != 0 {
		t.Fatalf("leftovers: %v %v %v", objs, nets, vols)
	}
}

func TestRealHardeningFlags(t *testing.T) {
	e, c := realExec(t)
	ctx := context.Background()
	lab := e.labels("real2")
	if _, err := c.NetworkCreate(ctx, "cwh-job-real2", lab); err != nil {
		t.Fatal(err)
	}
	defer c.NetworkRemove(ctx, "cwh-job-real2")
	if err := c.VolumeCreate(ctx, "cwh-vol-real2", lab); err != nil {
		t.Fatal(err)
	}
	defer c.VolumeRemove(ctx, "cwh-vol-real2")
	_ = c.ImagePull(ctx, "alpine:3.20", nil)
	id, err := c.ContainerCreate(ctx, ContainerSpec{Name: "cwh-job-real2", Image: "alpine:3.20", Cmd: []string{"sleep", "5"}, Labels: lab, Network: "cwh-job-real2", Volume: "cwh-vol-real2", Memory: 128 << 20, NanoCPUs: 5e8, PidsLimit: 1024})
	if err != nil {
		t.Fatal(err)
	}
	defer c.ContainerRemove(ctx, id)
	doc, err := c.ContainerInspect(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	h := doc["HostConfig"].(map[string]any)
	if h["Privileged"] != false || h["Init"] != true || h["PidsLimit"] != float64(1024) || h["Memory"] != float64(128<<20) || h["MemorySwap"] != float64(128<<20) {
		t.Fatalf("%v", h)
	}
	if so, _ := h["SecurityOpt"].([]any); len(so) != 1 || !strings.Contains(so[0].(string), "no-new-privileges") {
		t.Fatalf("%v", so)
	}
	for _, m := range doc["Mounts"].([]any) {
		if mm := m.(map[string]any); mm["Type"] != "volume" {
			t.Fatalf("only the volume may be mounted: %v", mm)
		}
	}
}

func TestRealStepTimeoutAndCancelCleanUp(t *testing.T) {
	e, c := realExec(t)
	res := e.Run(context.Background(), realPayload("real3", proto.StepSpec{Name: "slow", Run: "sleep 60", Timeout: "2s"}), &sink{})
	if res.Conclusion != "timed_out" {
		t.Fatalf("%+v", res)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(3 * time.Second); cancel() }()
	if res := e.Run(ctx, realPayload("real4", proto.StepSpec{Name: "slow", Run: "sleep 60"}), &sink{}); res.Conclusion != "cancelled" {
		t.Fatalf("%+v", res)
	}
	for _, id := range []string{"real3", "real4"} {
		if objs, _ := c.ContainerList(context.Background(), LabelJob+"="+id); len(objs) != 0 {
			t.Fatalf("%s left containers: %v", id, objs)
		}
	}
}

func TestRealServiceWithHealthcheckIsReachableByName(t *testing.T) {
	e, c := realExec(t)
	e.Cfg.ServiceWait = 60 * time.Second
	p := realPayload("realsvc1", proto.StepSpec{Name: "reach", Run: "ping -c 1 -W 2 db && echo reached-db"})
	// becomes healthy only after 2 s, proving the Job waits for the healthcheck
	p.Services = []proto.ServiceSpec{{Name: "db", Image: "alpine:3.20", Command: []string{"sh", "-c", "sleep 2; touch /ready; sleep 300"},
		Healthcheck: &proto.HealthSpec{Command: []string{"test", "-f", "/ready"}, Interval: "1s", Retries: 20}}}
	sk := &sink{}
	start := time.Now()
	res := e.Run(context.Background(), p, sk)
	if res.Conclusion != "success" || !sk.has("reached-db") {
		t.Fatalf("%+v %v", res, sk.lines)
	}
	if time.Since(start) < 2*time.Second {
		t.Fatal("the Job must wait for the healthcheck")
	}
	objs, _ := c.ContainerList(context.Background(), LabelJob+"=realsvc1")
	if len(objs) != 0 {
		t.Fatalf("service containers must be removed: %v", objs)
	}
}

func TestRealFailingServiceFailsTheJobWithItsLogs(t *testing.T) {
	e, _ := realExec(t)
	p := realPayload("realsvc2", proto.StepSpec{Name: "never", Run: "echo no"})
	p.Services = []proto.ServiceSpec{{Name: "bad", Image: "alpine:3.20", Command: []string{"sh", "-c", "echo database exploded; exit 1"}}}
	sk := &sink{}
	res := e.Run(context.Background(), p, sk)
	if res.Conclusion != "failure" || res.Infrastructure || !strings.Contains(res.Reason, `service "bad"`) {
		t.Fatalf("%+v", res)
	}
}
