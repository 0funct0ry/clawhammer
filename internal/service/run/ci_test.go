package run

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func ciBackend(t *testing.T) (*env, *Backend, *store.Run, *store.Job) {
	e := newEnv(t)
	be := &Backend{Service: e.s, Blobs: blob.NewLocal(t.TempDir()), ServerURL: "http://x", CloneBase: "http://x"}
	e.repo.DefaultBranch = "main"
	run := e.create("", false, jp("a"))
	run.Ref = "refs/heads/main"
	jobs, _ := e.s.Store.Q().JobsOfRun(e.ctx, run.ID)
	return e, be, run, jobs[0]
}

func setSpec(j *store.Job, sp ExecSpec) { b, _ := json.Marshal(sp); j.Spec = string(b) }

// persistSpec also stores the spec (ReportArtifact reads the Job from the database).
func persistSpec(t *testing.T, e *env, j *store.Job, sp ExecSpec) {
	t.Helper()
	setSpec(j, sp)
	if _, err := e.s.Store.DB.ExecContext(e.ctx, `UPDATE jobs SET spec = ? WHERE id = ?`, j.Spec, j.ID); err != nil {
		t.Fatal(err)
	}
}

func TestCachePlanScopingAndCommit(t *testing.T) {
	e, be, run, j := ciBackend(t)
	setSpec(j, ExecSpec{Cache: []CacheDecl{{Key: "go-${ git.sha }", Paths: []string{"/go/pkg"}, RestoreKeys: []string{"go-"}}}, Steps: []StepSpec{{Run: "x"}}})
	p, err := be.payload(e.ctx, j, run, false)
	if err != nil {
		t.Fatal(err)
	}
	c := p.Caches[0]
	if c.Result != "miss" || c.SaveKey == "" || c.RestoreKey != "" || !strings.HasPrefix(c.Key, "go-") {
		t.Fatalf("first run: %+v", c)
	}

	// the Runner uploads and commits
	data := []byte("cache-bytes")
	if _, err := be.Blobs.PutStream(e.ctx, c.SaveKey, bytes.NewReader(data), int64(len(data))); err != nil {
		t.Fatal(err)
	}
	if err := be.CommitCache(e.ctx, j.ID, proto.CacheCommit{Key: c.Key, Version: c.Version, BlobKey: c.SaveKey, Size: int64(len(data)), SHA256: "h"}); err != nil {
		t.Fatal(err)
	}
	// second Run: exact hit, no save
	p, _ = be.payload(e.ctx, j, run, false)
	c2 := p.Caches[0]
	if c2.Result != "hit" || c2.RestoreKey != c.SaveKey || c2.SaveKey != "" {
		t.Fatalf("second run: %+v", c2)
	}
	// different key with a restore_keys prefix: partial, and a save is planned
	setSpec(j, ExecSpec{Cache: []CacheDecl{{Key: "go-other", Paths: []string{"/go/pkg"}, RestoreKeys: []string{"go-"}}}, Steps: []StepSpec{{Run: "x"}}})
	p, _ = be.payload(e.ctx, j, run, false)
	if c3 := p.Caches[0]; c3.Result != "partial" || c3.MatchedKey != c.Key || c3.SaveKey == "" {
		t.Fatalf("partial: %+v", c3)
	}
	// different paths => different version => miss
	setSpec(j, ExecSpec{Cache: []CacheDecl{{Key: c.Key, Paths: []string{"/other"}}}, Steps: []StepSpec{{Run: "x"}}})
	if p, _ = be.payload(e.ctx, j, run, false); p.Caches[0].Result != "miss" {
		t.Fatal("version must include the paths")
	}

	// a PR Run reads the default-branch cache but writes only to pr:<n> (CommitCache reads the stored Run)
	setSpec(j, ExecSpec{Cache: []CacheDecl{{Key: c.Key, Paths: []string{"/go/pkg"}}}, Steps: []StepSpec{{Run: "x"}}})
	pr := *run
	pr.Trigger, pr.Ref = "pr", "refs/pull/7/head"
	snap, _ := json.Marshal(map[string]any{"event": plan.Event{Kind: plan.KindPullRequest, PR: &plan.PREvent{Number: 7, Base: "main"}}})
	pr.SpecSnapshot = string(snap)
	if _, err := e.s.Store.DB.ExecContext(e.ctx, `UPDATE runs SET trigger = 'pr', ref = ?, spec_snapshot = ? WHERE id = ?`, pr.Ref, pr.SpecSnapshot, run.ID); err != nil {
		t.Fatal(err)
	}
	if p, _ = be.payload(e.ctx, j, &pr, false); p.Caches[0].Result != "hit" {
		t.Fatalf("PR must read the base cache: %+v", p.Caches[0])
	}
	setSpec(j, ExecSpec{Cache: []CacheDecl{{Key: "pr-only", Paths: []string{"/go/pkg"}}}, Steps: []StepSpec{{Run: "x"}}})
	p, _ = be.payload(e.ctx, j, &pr, false)
	sk := p.Caches[0].SaveKey
	_, _ = be.Blobs.PutStream(e.ctx, sk, strings.NewReader("pr"), 2)
	if err := be.CommitCache(e.ctx, j.ID, proto.CacheCommit{Key: "pr-only", Version: p.Caches[0].Version, BlobKey: sk, Size: 2}); err != nil {
		t.Fatal(err)
	}
	row, err := e.s.Store.Q().FindCache(e.ctx, e.repo.ID, "pr:7", "pr-only", p.Caches[0].Version)
	if err != nil || row.Scope != "pr:7" {
		t.Fatal("PR cache must be written to pr:7", row, err)
	}
	// ...and the main Run cannot see it
	if p, _ = be.payload(e.ctx, j, run, false); p.Caches[0].Result != "miss" {
		t.Fatal("a PR cache must never be read by a branch Run")
	}

	// duplicate commit loses cleanly and removes its object
	_, _ = be.Blobs.PutStream(e.ctx, "caches/"+e.repo.ID+"/dup", strings.NewReader("zz"), 2)
	if err := be.CommitCache(e.ctx, j.ID, proto.CacheCommit{Key: "pr-only", Version: p.Caches[0].Version, BlobKey: "caches/" + e.repo.ID + "/dup", Size: 2}); err == nil {
		t.Fatal("second commit of the same entry must fail")
	}
	if _, err := be.Blobs.Stat(e.ctx, "caches/"+e.repo.ID+"/dup"); err == nil {
		t.Fatal("losing object must be deleted")
	}
	// foreign keys are refused
	if err := be.CommitCache(e.ctx, j.ID, proto.CacheCommit{Key: "k", BlobKey: "caches/other/x"}); err == nil {
		t.Fatal("key outside the Repository")
	}
}

func TestCacheQuotaEvictsLRU(t *testing.T) {
	e, be, run, j := ciBackend(t)
	be.Limits = CILimits{CacheQuota: 25, MaxCacheBytes: 100, ArtifactQuota: 1 << 20}
	for i, k := range []string{"a", "b", "c"} {
		setSpec(j, ExecSpec{Cache: []CacheDecl{{Key: k, Paths: []string{"/x"}}}, Steps: []StepSpec{{Run: "x"}}})
		e.now = e.now.Add(1e9)
		p, _ := be.payload(e.ctx, j, run, false)
		pl := p.Caches[0]
		data := bytes.Repeat([]byte{'x'}, 10)
		_, _ = be.Blobs.PutStream(e.ctx, pl.SaveKey, bytes.NewReader(data), 10)
		if err := be.CommitCache(e.ctx, j.ID, proto.CacheCommit{Key: k, Version: pl.Version, BlobKey: pl.SaveKey, Size: 10}); err != nil {
			t.Fatal(i, err)
		}
	}
	rows, _ := e.s.Store.Q().ListCaches(e.ctx, e.repo.ID)
	if len(rows) != 2 {
		t.Fatalf("quota 25 with 10-byte entries keeps 2, have %d", len(rows))
	}
	for _, r := range rows {
		if r.Key == "a" {
			t.Fatal("the least recently used entry must go first")
		}
	}
}

func TestReportArtifactVerifiesAndEnforcesQuota(t *testing.T) {
	e, be, run, j := ciBackend(t)
	be.Limits = CILimits{MaxArtifactBytes: 50, ArtifactQuota: 80, CacheQuota: 1 << 20}
	persistSpec(t, e, j, ExecSpec{Artifacts: []ArtifactDecl{{Name: "dist/out", Paths: []string{"dist/**"}, Expire: "1h"}, {Name: "dist/out", Paths: []string{"x"}}}, Steps: []StepSpec{{Run: "x"}}})
	p, _ := be.payload(e.ctx, j, run, false)
	if len(p.Artifacts) != 2 || p.Artifacts[0].BlobKey == p.Artifacts[1].BlobKey || !strings.HasSuffix(p.Artifacts[1].BlobKey, "dist_out-2.tar.zst") {
		t.Fatalf("keys: %+v", p.Artifacts)
	}
	if p.Artifacts[0].When != "success" || p.Artifacts[0].MaxBytes != 50 {
		t.Fatalf("%+v", p.Artifacts[0])
	}
	up := func(key string, n int) proto.ArtifactReport {
		_, _ = be.Blobs.PutStream(e.ctx, key, bytes.NewReader(bytes.Repeat([]byte{'a'}, n)), int64(n))
		return proto.ArtifactReport{Name: "dist/out", BlobKey: key, Size: int64(n), SHA256: "h", FileCount: 2}
	}
	if err := be.ReportArtifact(e.ctx, j.ID, up(p.Artifacts[0].BlobKey, 40)); err != nil {
		t.Fatal(err)
	}
	rows, _ := e.s.Store.Q().ArtifactsOfRun(e.ctx, run.ID)
	if len(rows) != 1 || rows[0].ExpiresAt == nil || rows[0].ExpiresAt.Sub(e.now) > 61*60*1e9 || rows[0].ExpiresAt.Sub(e.now) < 59*60*1e9 {
		t.Fatalf("expire: 1h must be honoured: %d rows, exp=%v now=%v", len(rows), rows[0].ExpiresAt, e.now)
	}
	// size mismatch is refused and removed
	bad := up(p.Artifacts[1].BlobKey, 10)
	bad.Size = 11
	if err := be.ReportArtifact(e.ctx, j.ID, bad); err == nil {
		t.Fatal("size mismatch")
	}
	if _, err := be.Blobs.Stat(e.ctx, p.Artifacts[1].BlobKey); err == nil {
		t.Fatal("object of a refused artifact must be deleted")
	}
	// quota (80): 40 used + 45 > 80
	over := up(p.Artifacts[1].BlobKey, 45)
	over.Name = "second"
	if err := be.ReportArtifact(e.ctx, j.ID, over); err == nil {
		t.Fatal("quota")
	}
	// keys of other Jobs are refused
	if err := be.ReportArtifact(e.ctx, j.ID, proto.ArtifactReport{Name: "x", BlobKey: "artifacts/other/job/x.tar.zst"}); err == nil {
		t.Fatal("foreign key")
	}
	// the claim now shows the remaining quota as the cap
	setSpec(j, ExecSpec{Artifacts: []ArtifactDecl{{Name: "more", Paths: []string{"x"}}}, Steps: []StepSpec{{Run: "x"}}})
	if p, _ = be.payload(e.ctx, j, run, false); p.Artifacts[0].MaxBytes != 40 {
		t.Fatalf("remaining quota is the cap: %d", p.Artifacts[0].MaxBytes)
	}
}

func TestSweepArtifactsAndCaches(t *testing.T) {
	e, be, run, j := ciBackend(t)
	past := e.now.Add(-1e9)
	_, _ = be.Blobs.PutStream(e.ctx, "artifacts/x", strings.NewReader("zz"), 2)
	_ = e.s.Store.Q().InsertArtifact(e.ctx, &store.ArtifactRow{RepoID: e.repo.ID, RunID: run.ID, JobID: j.ID, Name: "n", BlobKey: "artifacts/x", Size: 2, ExpiresAt: &past}, e.now)
	if n, err := be.SweepArtifacts(e.ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := be.Blobs.Stat(e.ctx, "artifacts/x"); err == nil {
		t.Fatal("blob must be removed")
	}
	_, _ = be.Blobs.PutStream(e.ctx, "caches/c", strings.NewReader("zz"), 2)
	_ = e.s.Store.Q().InsertCache(e.ctx, &store.CacheRow{RepoID: e.repo.ID, Scope: "s", Key: "k", Version: "v", BlobKey: "caches/c", Size: 2}, e.now.Add(-30*24*3600*1e9))
	if n, _ := be.SweepCaches(e.ctx); n != 1 {
		t.Fatal("stale cache must be swept")
	}
}

func TestExecutorCapabilityMatching(t *testing.T) {
	for _, c := range []struct {
		job  string
		o    ClaimOptions
		want bool
	}{
		{"", ClaimOptions{Executor: "docker"}, true},
		{"container", ClaimOptions{Executor: "docker"}, true},
		{"container", ClaimOptions{Executor: "shell", AllowShell: true}, false},
		{"shell", ClaimOptions{Executor: "docker"}, false},
		{"shell", ClaimOptions{Executor: "docker", AllowShell: true}, true},
		{"shell", ClaimOptions{Executor: "shell", AllowShell: true}, true},
	} {
		if got := executorEligible(c.job, c.o); got != c.want {
			t.Errorf("job %q on %+v: %v want %v", c.job, c.o, got, c.want)
		}
	}
}

func TestPayloadRendersServicesWithSecretsAndForkFlag(t *testing.T) {
	e, be, run, j := ciBackend(t)
	sp := ExecSpec{ServiceDecls: []ServiceDecl{{Name: "db", Image: "postgres:${ vars.PGV }", Env: []KV{{"POSTGRES_PASSWORD", "${ secrets.DBPW }"}}, Ports: []int{5432},
		Healthcheck: &HealthDecl{Command: []string{"pg_isready"}, Interval: "2s", Retries: 5}}}, Steps: []StepSpec{{Run: "x"}}}
	setSpec(j, sp)
	_ = e.s.Store.Q().PutVariable(e.ctx, &store.VariableRow{ScopeKind: store.ScopeRepo, ScopeID: e.repo.ID, Name: "PGV", Value: "16"}, e.now)
	be.Box = testBox(t)
	putSecret(t, e, be, "DBPW", "s3cr3t-pw-value")
	p, err := be.payload(e.ctx, j, run, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Services) != 1 || p.Services[0].Image != "postgres:16" || p.Services[0].Env["POSTGRES_PASSWORD"] != "s3cr3t-pw-value" ||
		p.Services[0].Healthcheck == nil || p.Services[0].Healthcheck.Retries != 5 || p.Services[0].Ports[0] != 5432 {
		t.Fatalf("%+v", p.Services)
	}
	if p.ForkPR {
		t.Fatal("same-repo Run is not a fork PR")
	}
	fork := *run
	fork.HeadRepoID = "some-other-repo"
	if p, _ = be.payload(e.ctx, j, &fork, false); !p.ForkPR {
		t.Fatal("a Run whose head Repository differs must be flagged ForkPR")
	}
}

func TestClaimScopeMatchingAndConcurrency(t *testing.T) {
	e := newEnv(t)
	e.create("", false, jp("a"), jp("b"))
	e.sched()
	claim := func(o ClaimOptions) *store.Job {
		o.Labels = []string{"linux"}
		j, _, err := e.s.Claim(e.ctx, o)
		if err != nil {
			t.Fatal(err)
		}
		return j
	}
	if claim(ClaimOptions{RunnerID: "r", Scope: "owner", ScopeID: "someone-else"}) != nil {
		t.Fatal("an owner Runner of another Owner must not claim")
	}
	if claim(ClaimOptions{RunnerID: "r", Scope: "repo", ScopeID: "another-repo"}) != nil {
		t.Fatal("a repo Runner of another Repository must not claim")
	}
	j1 := claim(ClaimOptions{RunnerID: "r", Scope: "owner", ScopeID: e.repo.OwnerID, MaxConcurrency: 1})
	if j1 == nil {
		t.Fatal("an owner Runner claims its Owner's Repositories")
	}
	if claim(ClaimOptions{RunnerID: "r", Scope: "owner", ScopeID: e.repo.OwnerID, MaxConcurrency: 1}) != nil {
		t.Fatal("max_concurrency is enforced server-side")
	}
	if j2 := claim(ClaimOptions{RunnerID: "r", Scope: "repo", ScopeID: e.repo.ID, MaxConcurrency: 2}); j2 == nil {
		t.Fatal("a repo Runner claims its Repository; a second slot is free")
	}
	for _, c := range []struct {
		scope, id string
		want      bool
	}{{"site", "", true}, {"", "", true}, {"owner", "o", true}, {"owner", "x", false}, {"owner", "", false}, {"repo", "r", true}, {"repo", "o", false}, {"bogus", "o", false}} {
		if got := scopeMatches(c.scope, c.id, "r", "o"); got != c.want {
			t.Errorf("scopeMatches(%q,%q) = %v", c.scope, c.id, got)
		}
	}
}

func TestReleaseRunnerRequeuesItsJobs(t *testing.T) {
	e := newEnv(t)
	run := e.create("", false, jp("a"))
	j := e.claim()
	if j == nil || j.RunnerID != "r1" {
		t.Fatal("claim")
	}
	if err := e.s.ReleaseRunner(e.ctx, "r1", "Runner removed"); err != nil {
		t.Fatal(err)
	}
	jobs, _ := e.s.Store.Q().JobsOfRun(e.ctx, run.ID)
	if jobs[0].Status != store.JobQueued || jobs[0].Attempt != 2 || jobs[0].RunnerID != "" {
		t.Fatalf("a removed Runner's Job is requeued as an infrastructure failure: %+v", jobs[0])
	}
	if err := e.s.ReleaseRunner(e.ctx, "nobody", "x"); err != nil {
		t.Fatal(err)
	}
}
