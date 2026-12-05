package shell

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

type sink struct {
	mu      sync.Mutex
	lines   []string
	steps   []proto.StepUpdate
	arts    []proto.ArtifactReport
	commits []proto.CacheCommit
	results []proto.CacheResult
}

func (s *sink) Line(step int, stream, text string) {
	s.mu.Lock()
	s.lines = append(s.lines, text)
	s.mu.Unlock()
}
func (s *sink) Step(u proto.StepUpdate) { s.mu.Lock(); s.steps = append(s.steps, u); s.mu.Unlock() }
func (s *sink) Artifact(a proto.ArtifactReport) error {
	s.arts = append(s.arts, a)
	return nil
}
func (s *sink) CacheCommit(c proto.CacheCommit) error { s.commits = append(s.commits, c); return nil }
func (s *sink) CacheResults(r []proto.CacheResult)    { s.results = r }
func (s *sink) text() string                          { s.mu.Lock(); defer s.mu.Unlock(); return strings.Join(s.lines, "\n") }
func (s *sink) concl(idx int) string {
	last := ""
	for _, u := range s.steps {
		if u.Idx == idx && u.Status == "completed" {
			last = u.Conclusion
		}
	}
	return last
}

func newExec(t *testing.T) (*Executor, string) {
	work := t.TempDir()
	e, err := New(Config{AllowShell: true, WorkDir: work, ServerURL: "http://srv", KillGrace: 300 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	e.Checkout = func(_ context.Context, o client.CheckoutOptions) error {
		return os.WriteFile(filepath.Join(o.Dir, "main.go"), []byte("package main"), 0o644)
	}
	return e, work
}

func job(steps ...proto.StepSpec) *proto.JobPayload {
	for i := range steps {
		steps[i].Idx = i
	}
	return &proto.JobPayload{JobID: "J1", RunID: "R1", RunNumber: 4, Attempt: 1, JobKey: "build", RepoOwner: "o", RepoName: "r", SHA: "abcdef123456", Ref: "refs/heads/main",
		Image: "ignored:1", Steps: steps, Executor: "shell", Context: map[string]any{"git": map[string]any{"event": "push", "actor": "sarah", "branch": "main"}}}
}

func TestRefusesWithoutAllowShell(t *testing.T) {
	if _, err := New(Config{WorkDir: t.TempDir()}); err == nil || err.Error() != `executor "shell" requires allow_shell = true` {
		t.Fatalf("%v", err)
	}
}

func TestWarningFirstEnvironmentIsolationAndWorkdir(t *testing.T) {
	t.Setenv("RUNNER_TOKEN_CANARY", "super-secret-canary")
	e, work := newExec(t)
	sk := &sink{}
	res := e.Run(context.Background(), job(
		proto.StepSpec{Name: "env", Run: "env | sort; pwd; ls", Env: map[string]string{"STEP_VAR": "s"}},
		proto.StepSpec{Name: "sub", Run: "mkdir -p deep && echo in:$(pwd)", Workdir: "deep"},
	), sk)
	if res.Conclusion != "success" {
		t.Fatalf("%+v\n%s", res, sk.text())
	}
	if !strings.HasPrefix(sk.lines[0], "\x1b[1;31mWARNING: this Job runs with the shell executor on the Runner's host, without a Sandbox, as OS user ") || !strings.HasSuffix(sk.lines[0], "\x1b[0m") {
		t.Fatalf("first line must be the red warning: %q", sk.lines[0])
	}
	out := sk.text()
	if strings.Contains(out, "super-secret-canary") || strings.Contains(out, "RUNNER_TOKEN_CANARY") {
		t.Fatal("the Runner's environment must never be inherited")
	}
	for _, want := range []string{"CI=true", "CLAWHAMMER_JOB=build", "CLAWHAMMER_RUN_NUMBER=4", "STEP_VAR=s", "main.go", "CLAWHAMMER_SERVER_URL=http://srv", "HOME=", "TMPDIR=", "PATH="} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
	ws := ""
	for _, l := range sk.lines {
		if strings.HasPrefix(l, "CLAWHAMMER_WORKSPACE=") {
			ws = strings.TrimPrefix(l, "CLAWHAMMER_WORKSPACE=")
		}
	}
	real := "" // macOS resolves /var to /private/var in the Step's pwd: take it from the Step's own PWD
	for _, l := range sk.lines {
		if strings.HasPrefix(l, "PWD=") {
			real = strings.TrimPrefix(l, "PWD=")
		}
	}
	if real == "" {
		t.Fatal("no PWD line")
	}
	if !strings.HasPrefix(ws, work) || !strings.HasSuffix(ws, "workspace") || !strings.Contains(out, real+"\n") {
		t.Fatalf("workspace %q must be the real path and the Step's cwd", ws)
	}
	if !strings.Contains(out, "in:"+real+"/deep") {
		t.Fatalf("workdir: %s", out)
	}
	if ents, _ := os.ReadDir(work); len(ents) != 0 {
		t.Fatalf("the work directory must be deleted after the Job: %v", ents)
	}
}

func TestExitCodesSetEAndContinueOnError(t *testing.T) {
	e, _ := newExec(t)
	sk := &sink{}
	res := e.Run(context.Background(), job(
		proto.StepSpec{Name: "e", Run: "false; echo SHOULD_NOT_PRINT"},
		proto.StepSpec{Name: "skipped", Run: "echo never"},
		proto.StepSpec{Name: "always", Run: "echo cleanup", When: "always()"},
	), sk)
	if res.Conclusion != "failure" || sk.concl(0) != "failure" || sk.concl(1) != "skipped" || sk.concl(2) != "success" {
		t.Fatalf("%+v %v", res, sk.steps)
	}
	if strings.Contains(sk.text(), "SHOULD_NOT_PRINT") || !strings.Contains(sk.text(), "cleanup") {
		t.Fatal(sk.text())
	}
	sk = &sink{}
	res = e.Run(context.Background(), job(proto.StepSpec{Name: "x", Run: "exit 3", ContinueOnError: true}, proto.StepSpec{Name: "y", Run: "echo ok"}), sk)
	if res.Conclusion != "success" {
		t.Fatalf("%+v", res)
	}
	ignored := false
	for _, u := range sk.steps {
		ignored = ignored || (u.Idx == 0 && u.Ignored && u.ExitCode == 3)
	}
	if !ignored {
		t.Fatal("continue_on_error step must be reported ignored with its exit code")
	}
	// undefined variables fail under set -u
	if res = e.Run(context.Background(), job(proto.StepSpec{Name: "u", Run: "echo $NOPE_UNDEFINED"}), &sink{}); res.Conclusion != "failure" {
		t.Fatal("set -u must apply")
	}
}

func TestBashShellPipefail(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not installed")
	}
	e, _ := newExec(t)
	st := proto.StepSpec{Name: "p", Run: "false | cat; echo after", Shell: "bash"}
	if res := e.Run(context.Background(), job(st), &sink{}); res.Conclusion != "failure" {
		t.Fatal("bash steps run with pipefail")
	}
}

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

func TestCancelKillsTheWholeProcessGroup(t *testing.T) {
	e, _ := newExec(t)
	sk := &sink{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan proto.Result, 1)
	go func() {
		done <- e.Run(ctx, job(proto.StepSpec{Name: "s", Run: "sleep 60 & echo child:$!; wait"}), sk)
	}()
	var pid int
	for i := 0; i < 200 && pid == 0; i++ {
		time.Sleep(25 * time.Millisecond)
		sk.mu.Lock()
		for _, l := range sk.lines {
			if strings.HasPrefix(l, "child:") {
				pid, _ = strconv.Atoi(strings.TrimPrefix(l, "child:"))
			}
		}
		sk.mu.Unlock()
	}
	if pid == 0 {
		t.Fatal("child never started: " + sk.text())
	}
	cancel()
	select {
	case res := <-done:
		if res.Conclusion != "cancelled" {
			t.Fatalf("%+v", res)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("cancel did not stop the Job")
	}
	deadline := time.Now().Add(3 * time.Second)
	for alive(pid) && time.Now().Before(deadline) {
		time.Sleep(25 * time.Millisecond)
	}
	if alive(pid) {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Fatal("the background child must die with the process group")
	}
}

func TestStepTimeoutEscalatesToSigkill(t *testing.T) {
	e, _ := newExec(t)
	sk := &sink{}
	start := time.Now()
	// the shell ignores SIGTERM, so only SIGKILL after the grace period ends it
	res := e.Run(context.Background(), job(
		proto.StepSpec{Name: "slow", Run: "trap '' TERM; sleep 30", Timeout: "1s"},
		proto.StepSpec{Name: "after", Run: "echo no"},
	), sk)
	if res.Conclusion != "timed_out" || sk.concl(0) != "timed_out" || sk.concl(1) != "skipped" {
		t.Fatalf("%+v %v", res, sk.steps)
	}
	if time.Since(start) > 8*time.Second {
		t.Fatal("too slow")
	}
}

func TestForkPullRequestIsRefused(t *testing.T) {
	e, work := newExec(t)
	p := job(proto.StepSpec{Name: "s", Run: "touch /tmp/should-never-exist-$$"})
	p.ForkPR = true
	sk := &sink{}
	res := e.Run(context.Background(), p, sk)
	if res.Conclusion != "failure" || res.Infrastructure || res.Reason != "shell executor is not allowed for fork pull requests" {
		t.Fatalf("%+v", res)
	}
	if len(sk.steps) != 0 {
		t.Fatal("no Step may run")
	}
	if ents, _ := os.ReadDir(work); len(ents) != 0 {
		t.Fatal("nothing must be created")
	}
}

func TestArtifactsAndCachesStayInsideTheWorkspace(t *testing.T) {
	e, _ := newExec(t)
	st := blob.NewLocal(t.TempDir())
	e.Cfg.Storage = st
	p := job(proto.StepSpec{Name: "build", Run: "mkdir -p dist && echo hi > dist/a.txt && echo secret > ../outside.txt"})
	p.Artifacts = []proto.ArtifactSpec{
		{Name: "dist", Paths: []string{"dist/**"}, When: "success", BlobKey: "artifacts/R1/J1/dist.tar.zst"},
		{Name: "escape", Paths: []string{"../outside.txt", "/etc/hostname"}, When: "success", BlobKey: "artifacts/R1/J1/escape.tar.zst"},
	}
	p.Caches = []proto.CachePlan{{Key: "k", Version: "v", Paths: []string{"dist", "/go/pkg/mod"}, Result: "miss", SaveKey: "caches/r/k.tar.zst", MaxBytes: 1 << 20}}
	sk := &sink{}
	if res := e.Run(context.Background(), p, sk); res.Conclusion != "success" {
		t.Fatalf("%+v\n%s", res, sk.text())
	}
	if len(sk.arts) != 1 || sk.arts[0].Name != "dist" || sk.arts[0].FileCount != 1 {
		t.Fatalf("only the inside-workspace artifact is uploaded: %+v\n%s", sk.arts, sk.text())
	}
	if !strings.Contains(sk.text(), "only allows paths inside the workspace") || !strings.Contains(sk.text(), `artifact "escape": no files matched`) {
		t.Fatal(sk.text())
	}
	// saved cache uses workspace/-prefixed names and restores into the next Job's workspace
	b, err := st.Get(context.Background(), "caches/r/k.tar.zst", 0, -1)
	if err != nil || len(sk.commits) != 1 {
		t.Fatal(err, sk.commits)
	}
	zr, _ := zstd.NewReader(bytes.NewReader(b))
	defer zr.Close()
	p2 := job(proto.StepSpec{Name: "use", Run: "cat dist/a.txt"})
	p2.Caches = []proto.CachePlan{{Key: "k", Version: "v", Paths: []string{"dist"}, Result: "hit", MatchedKey: "k", RestoreKey: "caches/r/k.tar.zst"}}
	sk2 := &sink{}
	if res := e.Run(context.Background(), p2, sk2); res.Conclusion != "success" || !strings.Contains(sk2.text(), "hi") || !strings.Contains(sk2.text(), "Cache restored from key k") {
		t.Fatalf("restore: %+v\n%s", res, sk2.text())
	}
}

func TestSweepRemovesOrphanedWorkDirs(t *testing.T) {
	e, work := newExec(t)
	_ = os.MkdirAll(filepath.Join(work, "dead-1", "workspace"), 0o755)
	_ = os.MkdirAll(filepath.Join(work, "live-2"), 0o755)
	n, err := e.Sweep(context.Background(), func(id string) bool { return id == "live" })
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := os.Stat(filepath.Join(work, "live-2")); err != nil {
		t.Fatal("active job dir must stay")
	}
}
