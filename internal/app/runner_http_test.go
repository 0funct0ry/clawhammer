package app

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/runner/agent"
	"github.com/0funct0ry/clawhammer/internal/runner/ci"
	"github.com/0funct0ry/clawhammer/internal/runner/executor/docker"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/runner/standalone"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const e2eYAML = `version: 1
name: e2e
on:
  manual: {}
jobs:
  build:
    runner: [gpu]
    artifacts:
      - name: out
        paths: [dist/**]
    steps:
      - run: echo hi
  other:
    runner: [nope]
    steps:
      - run: echo never
`

const blockerYAML = `version: 1
name: blocker
on:
  manual: {}
jobs:
  hang:
    runner: [gpu]
    steps:
      - run: sleep 100
`

// fakeExec plays the container executor: it streams logs, uploads an Artifact through the Job's
// HTTP storage and (for the "hang" Job) blocks until it is cancelled.
type fakeExec struct {
	mu   sync.Mutex
	jobs []string
}

func (f *fakeExec) Sweep(context.Context, func(string) bool) (int, error) { return 0, nil }

func (f *fakeExec) Run(ctx context.Context, p *proto.JobPayload, sink docker.Sink) proto.Result {
	f.mu.Lock()
	f.jobs = append(f.jobs, p.JobKey)
	f.mu.Unlock()
	sink.Line(-1, "stdout", "runner says hello; clone from "+p.CloneURL)
	sink.Step(proto.StepUpdate{Idx: 0, Status: "running"})
	sink.Line(0, "stdout", "step output")
	if p.JobKey == "hang" {
		<-ctx.Done()
		sink.Step(proto.StepUpdate{Idx: 0, Status: "completed", Conclusion: "cancelled"})
		return proto.Result{Conclusion: "cancelled", Reason: "cancelled"}
	}
	sink.Step(proto.StepUpdate{Idx: 0, Status: "completed", Conclusion: "success"})
	for _, a := range p.Artifacts {
		st := ci.StorageFor(sink, nil)
		var buf bytes.Buffer
		zw, _ := zstd.NewWriter(&buf)
		_ = zw.Close()
		n, err := st.PutStream(ctx, a.BlobKey, &buf, int64(buf.Len()))
		if err != nil {
			sink.Line(0, "stderr", "upload failed: "+err.Error())
			continue
		}
		_ = sink.(docker.CISink).Artifact(proto.ArtifactReport{Name: a.Name, BlobKey: a.BlobKey, Size: n, SHA256: "h", FileCount: 1})
	}
	return proto.Result{Conclusion: "success"}
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for i := 0; i < 300; i++ {
		if ok() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestStandaloneRunnerOverRealHTTP(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.dep.Log = slog.New(slog.NewTextHandler(os.Stderr, nil))
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	bl := blob.NewLocal(t.TempDir())
	be := &runsvc.Backend{Service: e.dep.Runs, Blobs: bl, ServerURL: srv.URL, CloneBase: srv.URL, Poll: 20 * time.Millisecond}
	e.dep.Backend = be
	e.dep.Runs.Start(ctx)
	putFile(t, e, base, ".clawhammer/pipelines/e2e.yaml", e2eYAML, "", "", ck, csrf)
	putFile(t, e, base, ".clawhammer/pipelines/blocker.yaml", blockerYAML, "", "", ck, csrf)
	q := e.dep.Store.Q()
	repo, _ := q.RepoByPath(ctx, "sarah", "site")

	// a repo admin creates a registration token; the CLI code registers with it
	w := e.do("POST", base+"/runners/registration_tokens", nil, ck, csrf)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	tok := w.json()["token"].(string)
	if !strings.HasPrefix(tok, "cwrt_") || !strings.Contains(w.json()["command"].(string), "clawhammer runner register --url") {
		t.Fatalf("%v", w.json())
	}
	cfgPath := filepath.Join(t.TempDir(), "runner.toml")
	var out bytes.Buffer
	if err := standalone.Register(ctx, standalone.RegisterOptions{URL: srv.URL, Token: tok, Name: "box", Labels: []string{"gpu"}, Version: "t", ConfigPath: cfgPath}, &out); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(cfgPath); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("runner.toml must be 0600: %v %v", fi, err)
	}
	if !strings.Contains(out.String(), "plain HTTP") {
		t.Fatalf("plain-HTTP warning missing: %s", out.String())
	}
	if err := standalone.Register(ctx, standalone.RegisterOptions{URL: srv.URL, Token: tok, ConfigPath: cfgPath}, io.Discard); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("a second register must refuse to overwrite: %v", err)
	}
	if err := standalone.Register(ctx, standalone.RegisterOptions{URL: srv.URL, Token: tok, ConfigPath: filepath.Join(t.TempDir(), "other.toml")}, io.Discard); err == nil {
		t.Fatal("the registration token is single use")
	}
	cfg, err := standalone.Load(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	rows, _ := q.RunnersOfScope(ctx, "repo", repo.ID)
	if len(rows) != 1 || rows[0].ID != cfg.ID || rows[0].Kind != "standalone" {
		t.Fatalf("%+v", rows)
	}

	// start the Runner (a fake executor stands in for Docker)
	fx := &fakeExec{}
	rctx, rcancel := context.WithCancel(ctx)
	a, fatal := standalone.Build(cfg, standalone.StartOptions{Version: "t", Sleep: func(context.Context, time.Duration) { time.Sleep(5 * time.Millisecond) }}, rcancel, func(string) {})
	a.Connect = func(context.Context) (agent.Executor, string, error) { return fx, "amd64", nil }
	a.Heartbeat, a.Recheck, a.ClaimWait = 40*time.Millisecond, 100*time.Millisecond, 300*time.Millisecond
	a.Start(rctx)
	defer func() { rcancel(); a.Wait() }()

	// label routing: "build" (gpu) runs on the Runner; "other" (nope) stays queued
	if w := e.do("POST", base+"/pipelines/e2e/runs", map[string]any{}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	waitFor(t, "the build Job to complete", func() bool {
		jobs, _ := q.JobsOfRun(ctx, mustRun(t, q, repo.ID, 1).ID)
		for _, j := range jobs {
			if j.Key == "build" && j.Status == store.JobCompleted {
				return true
			}
		}
		return false
	})
	jobs, _ := q.JobsOfRun(ctx, mustRun(t, q, repo.ID, 1).ID)
	var build, other *store.Job
	for _, j := range jobs {
		switch j.Key {
		case "build":
			build = j
		case "other":
			other = j
		}
	}
	if build.Conclusion != "success" || build.RunnerID != cfg.ID {
		t.Fatalf("%+v", build)
	}
	if other.Status != store.JobQueued {
		t.Fatalf("a Job needing a label no Runner has must stay queued: %+v", other)
	}
	// logs reached the server over HTTP
	lines, _ := e.dep.Logs.Read(ctx, build.ID, 1, 0, 100)
	var text []string
	for _, l := range lines {
		text = append(text, l.Text)
	}
	if !strings.Contains(strings.Join(text, "\n"), "step output") || !strings.Contains(strings.Join(text, "\n"), "clone from "+srv.URL) {
		t.Fatalf("logs: %v", text)
	}
	// the Artifact was uploaded through the server (HTTP storage) and registered
	arts, _ := q.ArtifactsOfRun(ctx, build.RunID)
	if len(arts) != 1 || arts[0].Name != "out" {
		t.Fatalf("%+v", arts)
	}
	if _, err := bl.Stat(ctx, arts[0].BlobKey); err != nil {
		t.Fatal("the object must be in the server's blob store:", err)
	}
	// Runner liveness
	rn, _ := q.RunnerByID(ctx, cfg.ID)
	if rn.Status != store.RunnerOnline || rn.LastSeenAt == nil || time.Since(*rn.LastSeenAt) > 5*time.Second || rn.EffectiveStatus(time.Now()) != store.RunnerOnline {
		t.Fatalf("%+v", rn)
	}
	foundLabel := false
	for _, l := range rn.Labels {
		foundLabel = foundLabel || l == "gpu"
	}
	if !foundLabel {
		t.Fatalf("labels declared by the Runner reach the server: %v", rn.Labels)
	}

	// cancel reaches the Runner through the heartbeat
	if w := e.do("POST", base+"/pipelines/blocker/runs", map[string]any{}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	var hang *store.Job
	waitFor(t, "the hang Job to run", func() bool {
		r := mustRun(t, q, repo.ID, 2)
		js, _ := q.JobsOfRun(ctx, r.ID)
		if len(js) == 1 && js[0].Status == store.JobRunning {
			hang = js[0]
			return true
		}
		return false
	})
	if w := e.do("POST", base+"/runs/2/cancel", map[string]any{}, ck, csrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	waitFor(t, "the cancelled Job to finish", func() bool {
		j, _ := q.JobByID(ctx, hang.ID)
		return j.Status == store.JobCompleted && j.Conclusion == store.ConclCancelled
	})

	// removing the Runner invalidates its token at once, requeues its running Job, and ends the Runner
	if w := e.do("POST", base+"/pipelines/blocker/runs", map[string]any{}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	var hang2 *store.Job
	waitFor(t, "the second hang Job to run", func() bool {
		js, _ := q.JobsOfRun(ctx, mustRun(t, q, repo.ID, 3).ID)
		if len(js) == 1 && js[0].Status == store.JobRunning {
			hang2 = js[0]
			return true
		}
		return false
	})
	if w := e.do("DELETE", "/api/v1/runners/"+cfg.ID, nil, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	j2, _ := q.JobByID(ctx, hang2.ID)
	if j2.Status != store.JobQueued || j2.Attempt != 2 {
		t.Fatalf("a removed Runner's Job is requeued: %+v", j2)
	}
	select {
	case err := <-fatal:
		if !strings.Contains(err.Error(), "token") {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the Runner must stop once the server rejects its token")
	}
}

func mustRun(t *testing.T, q *store.Q, repoID string, n int) *store.Run {
	t.Helper()
	r, err := q.RunByNumber(context.Background(), repoID, n)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
