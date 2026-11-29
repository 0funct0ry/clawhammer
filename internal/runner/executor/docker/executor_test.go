package docker

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

type sink struct {
	mu    sync.Mutex
	lines []string
	steps []proto.StepUpdate
}

func (s *sink) Line(step int, stream, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lines = append(s.lines, stream+":"+text)
}
func (s *sink) Step(u proto.StepUpdate) { s.mu.Lock(); s.steps = append(s.steps, u); s.mu.Unlock() }
func (s *sink) has(sub string) bool {
	for _, l := range s.lines {
		if strings.Contains(l, sub) {
			return true
		}
	}
	return false
}
func (s *sink) concl(idx int) string {
	last := ""
	for _, u := range s.steps {
		if u.Idx == idx && u.Status == "completed" {
			last = u.Conclusion
		}
	}
	return last
}

func newExec(t *testing.T) (*fakeDaemon, *Executor) {
	f, c := newFake(t)
	e := &Executor{C: c, Cfg: Config{InstanceID: "inst1", ServerURL: "http://x", TmpDir: t.TempDir(), DefaultCPUs: 1, DefaultMem: 768 << 20}}
	e.Checkout = func(_ context.Context, o client.CheckoutOptions) error {
		if err := os.MkdirAll(o.Dir, 0o755); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(o.Dir, "main.go"), []byte("package main"), 0o644)
	}
	return f, e
}

func payload(steps ...proto.StepSpec) *proto.JobPayload {
	for i := range steps {
		steps[i].Idx = i
	}
	return &proto.JobPayload{JobID: "J1", RunID: "R1", RunNumber: 7, Attempt: 1, JobKey: "build", RepoOwner: "o", RepoName: "r", SHA: "abcdef123456", Ref: "refs/heads/main",
		Image: "present:1", Steps: steps, CloneURL: "http://x/o/r.git", Context: map[string]any{"git": map[string]any{"event": "push", "actor": "sarah", "branch": "main"}}}
}

func echo(s string) func(io.Writer) { return func(w io.Writer) { frame(w, 1, s+"\n") } }

func TestRunSuccessCleanupAndEnv(t *testing.T) {
	f, e := newExec(t)
	f.execPlan = map[int]execBehaviour{1: {out: echo("hello")}}
	sk := &sink{}
	res := e.Run(context.Background(), payload(proto.StepSpec{Name: "s", Run: "echo hello", Env: map[string]string{"STEP": "1"}}), sk)
	if res.Conclusion != "success" {
		t.Fatalf("%+v\n%v", res, sk.lines)
	}
	if !sk.has("stdout:hello") || sk.concl(0) != "success" {
		t.Fatalf("%v %v", sk.lines, sk.steps)
	}
	env := strings.Join(toStrings(f.execs[0]["Env"]), " ")
	for _, want := range []string{"CI=true", "CLAWHAMMER_RUN_NUMBER=7", "CLAWHAMMER_REPOSITORY=o/r", "CLAWHAMMER_ACTOR=sarah", "CLAWHAMMER_WORKSPACE=/workspace", "STEP=1"} {
		if !strings.Contains(env, want) {
			t.Errorf("env lacks %s: %s", want, env)
		}
	}
	if cmd := toStrings(f.execs[0]["Cmd"]); cmd[0] != "/bin/sh" || !strings.HasPrefix(cmd[2], "set -eu\n") {
		t.Fatalf("%v", cmd)
	}
	// everything is torn down
	calls := strings.Join(f.calls, "\n")
	for _, want := range []string{"DELETE /containers/ctr1", "DELETE /networks/net1", "DELETE /volumes/cwh-vol-J1", "PUT /containers/ctr1/archive", "POST /containers/ctr1/start"} {
		if !strings.Contains(calls, want) {
			t.Errorf("missing call %s in\n%s", want, calls)
		}
	}
	if strings.Index(calls, "archive") > strings.Index(calls, "/start") {
		t.Fatal("the checkout must be uploaded before the container starts")
	}
	if ents, _ := os.ReadDir(e.Cfg.TmpDir); len(ents) != 0 {
		t.Fatal("temp checkout not removed")
	}
}

func toStrings(v any) []string {
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

func TestFailureStopsLaterStepsButAlwaysRuns(t *testing.T) {
	f, e := newExec(t)
	f.execPlan = map[int]execBehaviour{1: {exit: 2}, 3: {out: echo("cleanup")}}
	sk := &sink{}
	res := e.Run(context.Background(), payload(
		proto.StepSpec{Name: "fail", Run: "false"},
		proto.StepSpec{Name: "skipped", Run: "echo no"},
		proto.StepSpec{Name: "cleanup", Run: "echo cleanup", When: "always()"},
	), sk)
	if res.Conclusion != "failure" || res.Infrastructure {
		t.Fatalf("%+v", res)
	}
	if sk.concl(0) != "failure" || sk.concl(1) != "skipped" || sk.concl(2) != "success" {
		t.Fatalf("%v", sk.steps)
	}
	if len(f.execs) != 2 {
		t.Fatalf("the skipped Step must not exec: %d", len(f.execs))
	}
}

func TestContinueOnErrorIsIgnored(t *testing.T) {
	f, e := newExec(t)
	f.execPlan = map[int]execBehaviour{1: {exit: 1}}
	sk := &sink{}
	res := e.Run(context.Background(), payload(proto.StepSpec{Name: "flaky", Run: "x", ContinueOnError: true}, proto.StepSpec{Name: "next", Run: "y"}), sk)
	if res.Conclusion != "success" {
		t.Fatalf("%+v", res)
	}
	var ig bool
	for _, u := range sk.steps {
		if u.Idx == 0 && u.Status == "completed" {
			ig = u.Ignored && u.Conclusion == "failure"
		}
	}
	if !ig || sk.concl(1) != "success" {
		t.Fatalf("%v", sk.steps)
	}
}

func TestStepTimeoutKillsContainerAndTimesOutJob(t *testing.T) {
	f, e := newExec(t)
	f.execPlan = map[int]execBehaviour{1: {block: true}}
	sk := &sink{}
	res := e.Run(context.Background(), payload(proto.StepSpec{Name: "slow", Run: "sleep 99", Timeout: "1s"}, proto.StepSpec{Name: "after", Run: "x"}), sk)
	if res.Conclusion != "timed_out" {
		t.Fatalf("%+v", res)
	}
	if sk.concl(0) != "timed_out" || sk.concl(1) != "skipped" {
		t.Fatalf("%v", sk.steps)
	}
	if !strings.Contains(strings.Join(f.calls, "\n"), "POST /containers/ctr1/kill") {
		t.Fatal("a Step timeout must kill the container")
	}
}

func TestCancelStopsAndCleansUp(t *testing.T) {
	f, e := newExec(t)
	f.execPlan = map[int]execBehaviour{1: {block: true}}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(300 * time.Millisecond); cancel() }()
	res := e.Run(ctx, payload(proto.StepSpec{Name: "slow", Run: "sleep 99"}), &sink{})
	if res.Conclusion != "cancelled" {
		t.Fatalf("%+v", res)
	}
	calls := strings.Join(f.calls, "\n")
	if !strings.Contains(calls, "POST /containers/ctr1/stop") || !strings.Contains(calls, "DELETE /containers/ctr1") || !strings.Contains(calls, "DELETE /volumes/") {
		t.Fatalf("cleanup must run after cancel:\n%s", calls)
	}
}

func TestPullFailuresAreNotInfrastructure(t *testing.T) {
	f, e := newExec(t)
	f.pullErr = "pull access denied for x, repository does not exist or may require authorization"
	p := payload(proto.StepSpec{Name: "s", Run: "x"})
	p.Image = "private/img:1"
	res := e.Run(context.Background(), p, &sink{})
	if res.Conclusion != "failure" || res.Infrastructure || !strings.Contains(res.Reason, "private registries are not supported yet") {
		t.Fatalf("%+v", res)
	}
}

func TestDockerErrorsAreInfrastructure(t *testing.T) {
	f, e := newExec(t)
	f.failNet = true
	res := e.Run(context.Background(), payload(proto.StepSpec{Name: "s", Run: "x"}), &sink{})
	if !res.Infrastructure || !strings.Contains(res.Reason, "network") {
		t.Fatalf("%+v", res)
	}
	f.failNet = false
	_, e2 := newExec(t)
	e2.Checkout = func(context.Context, client.CheckoutOptions) error { return errors.New("connection refused") }
	if res := e2.Run(context.Background(), payload(proto.StepSpec{Name: "s", Run: "x"}), &sink{}); !res.Infrastructure {
		t.Fatalf("checkout network errors are infrastructure: %+v", res)
	}
}

func TestMissingShIsAJobFailure(t *testing.T) {
	f, e := newExec(t)
	f.startFail = "OCI runtime create failed: exec: \"/bin/sh\": executable file not found in $PATH"
	res := e.Run(context.Background(), payload(proto.StepSpec{Name: "s", Run: "x"}), &sink{})
	if res.Conclusion != "failure" || res.Infrastructure || !strings.Contains(res.Reason, "/bin/sh") {
		t.Fatalf("%+v", res)
	}
}

func TestResourceClampAndNotices(t *testing.T) {
	f, e := newExec(t)
	e.Cfg.MaxCPUs, e.Cfg.MaxMem = 2, 1<<30
	p := payload(proto.StepSpec{Name: "s", Run: "x"})
	p.CPUs, p.Memory, p.Notices = 8, "4GiB", []string{"cache is not supported yet and was ignored (arrives in a later release)"}
	sk := &sink{}
	e.Run(context.Background(), p, sk)
	h := f.created["HostConfig"].(map[string]any)
	if h["NanoCpus"] != float64(2e9) || h["Memory"] != float64(1<<30) {
		t.Fatalf("%v", h)
	}
	if !sk.has("limited to") || !sk.has("cache is not supported yet") {
		t.Fatalf("%v", sk.lines)
	}
}

func TestBashShellAndWorkdir(t *testing.T) {
	f, e := newExec(t)
	e.Run(context.Background(), payload(proto.StepSpec{Name: "s", Run: "x", Shell: "bash", Workdir: "sub/dir"}), &sink{})
	cmd := toStrings(f.execs[0]["Cmd"])
	if cmd[0] != "bash" || !strings.HasPrefix(cmd[2], "set -euo pipefail\n") || f.execs[0]["WorkingDir"] != "/workspace/sub/dir" {
		t.Fatalf("%v %v", cmd, f.execs[0]["WorkingDir"])
	}
}

func TestSweepOnlyThisInstanceAndInactiveJobs(t *testing.T) {
	f, e := newExec(t)
	mine := func(job string) map[string]string { return map[string]string{LabelInstance: "inst1", LabelJob: job} }
	other := map[string]string{LabelInstance: "inst2", LabelJob: "J9"}
	f.objects["containers"] = []map[string]any{{"Id": "c-old", "Labels": mine("old")}, {"Id": "c-live", "Labels": mine("live")}, {"Id": "c-other", "Labels": other}}
	f.objects["networks"] = []map[string]any{{"Id": "n-old", "Name": "n", "Labels": mine("old")}}
	f.objects["volumes"] = []map[string]any{{"Name": "v-old", "Labels": mine("old")}}
	n, err := e.Sweep(context.Background(), func(id string) bool { return id == "live" })
	if err != nil || n != 3 {
		t.Fatal(n, err)
	}
	calls := strings.Join(f.calls, "\n")
	if !strings.Contains(calls, "DELETE /containers/c-old") || strings.Contains(calls, "c-live") || strings.Contains(calls, "c-other") {
		t.Fatalf("sweeper must only touch stale objects of this instance:\n%s", calls)
	}
}

func TestStepWanted(t *testing.T) {
	ctx := map[string]any{"git": map[string]any{"branch": "main"}}
	cases := []struct {
		when   string
		failed bool
		want   bool
	}{{"", false, true}, {"", true, false}, {"always()", true, true}, {"failure()", false, false}, {"failure()", true, true}, {"success()", true, false}, {"git.branch == 'main'", false, true}, {"git.branch == 'dev'", false, false}}
	for _, c := range cases {
		if got := stepWanted(c.when, ctx, c.failed); got != c.want {
			t.Errorf("%q failed=%v: %v", c.when, c.failed, got)
		}
	}
}
