package release

import (
	"archive/tar"
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func tarZst(t *testing.T, files map[string]string) []byte {
	var tb bytes.Buffer
	tw := tar.NewWriter(&tb)
	for n, c := range files {
		_ = tw.WriteHeader(&tar.Header{Name: n, Mode: 0o644, Size: int64(len(c)), Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(c))
	}
	_ = tw.WriteHeader(&tar.Header{Name: "dir/", Typeflag: tar.TypeDir, Mode: 0o755})
	_ = tw.Close()
	var out bytes.Buffer
	zw, _ := zstd.NewWriter(&out)
	_, _ = zw.Write(tb.Bytes())
	_ = zw.Close()
	return out.Bytes()
}

// tagRun inserts a successful tag Run with one Artifact named "packages".
func (e *env) tagRun(t *testing.T, tag, snapshot string, files map[string]string) *store.Run {
	t.Helper()
	ctx := context.Background()
	now := time.Now()
	run := &store.Run{RepoID: e.repo.ID, PipelineStem: "release", Trigger: "tag", Ref: "refs/tags/" + tag, SHA: e.sha, Status: store.RunCompleted,
		Conclusion: store.ConclSuccess, SpecSnapshot: snapshot, CreatedAt: now}
	if err := e.st.Q().InsertRun(ctx, run, []*store.Job{{Key: "pack", Status: store.JobCompleted, QueuedAt: &now}}, nil); err != nil {
		t.Fatal(err)
	}
	jobs, _ := e.st.Q().JobsOfRun(ctx, run.ID)
	key := "artifacts/" + run.ID + "/" + jobs[0].ID + "/packages.tar.zst"
	if err := e.s.Blobs.Put(ctx, key, tarZst(t, files)); err != nil {
		t.Fatal(err)
	}
	art := &store.ArtifactRow{RepoID: e.repo.ID, RunID: run.ID, JobID: jobs[0].ID, Name: "packages", BlobKey: key, Size: 1, FileCount: len(files)}
	if err := e.st.Q().InsertArtifact(ctx, art, now); err != nil {
		t.Fatal(err)
	}
	return run
}

const snapDraft = `{"model":{"release":{"assets":["packages/*.tar.gz"],"draft":true}}}`
const snapPublish = `{"model":{"release":{"assets":["packages/*.tar.gz"]}}}`

func (e *env) outcome(t *testing.T, run *store.Run) *store.RunReleaseRow {
	o, err := e.st.Q().RunReleaseByRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestAttachCreatesDraftThenIdempotent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if err := e.s.Engine.UpdateRef(e.repo.OwnerID, e.repo.ID, "refs/tags/v0.1.0", "", e.sha); err != nil {
		t.Fatal(err)
	}
	run := e.tagRun(t, "v0.1.0", snapDraft, map[string]string{"a.tar.gz": "AAA", "notes.txt": "n", "sub/b.tar.gz": "BBB"})
	if err := e.s.AttachRun(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	o := e.outcome(t, run)
	if o.Status != AttachOK || o.AssetsAttached != 1 {
		t.Fatalf("%+v", o) // sub/b.tar.gz is not at the Artifact root of the glob
	}
	x, err := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v0.1.0")
	if err != nil || !x.Draft || x.CreatedVia != "pipeline" || x.SourceRunID != run.ID {
		t.Fatalf("%+v %v", x, err)
	}
	list, _ := e.st.Q().AssetsOfRelease(ctx, x.ID)
	if len(list) != 1 || list[0].Name != "a.tar.gz" || list[0].SourceArtifactID == "" || list[0].Size != 3 {
		t.Fatalf("%+v", list)
	}
	if err := e.s.AttachRun(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	list, _ = e.st.Q().AssetsOfRelease(ctx, x.ID)
	if len(list) != 1 {
		t.Fatal("re-attach replaces its own assets")
	}
	x2, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v0.1.0")
	if !x2.Draft {
		t.Fatal("an existing Release is never published by the Pipeline")
	}
}

func TestAttachPublishesAndRules(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_ = e.s.Engine.UpdateRef(e.repo.OwnerID, e.repo.ID, "refs/tags/v1.0.0", "", e.sha)
	run := e.tagRun(t, "v1.0.0", snapPublish, map[string]string{"a.tar.gz": "AAA"})
	if err := e.s.AttachRun(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	x, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v1.0.0")
	if x.Draft || x.PublishedAt == nil {
		t.Fatal("draft=false publishes on creation")
	}

	// a real upload of the same name blocks a later attach
	_ = e.s.Engine.UpdateRef(e.repo.OwnerID, e.repo.ID, "refs/tags/v1.1.0", "", e.sha)
	_, _ = e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1.1.0", Draft: true})
	_, _ = up(e, "v1.1.0", "a.tar.gz", "mine", false)
	run2 := e.tagRun(t, "v1.1.0", snapPublish, map[string]string{"a.tar.gz": "AAA"})
	if err := e.s.AttachRun(ctx, run2.ID); err != nil {
		t.Fatal(err)
	}
	if o := e.outcome(t, run2); o.Status != AttachFailed {
		t.Fatalf("collision with a manual asset fails: %+v", o)
	}
	rel, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v1.1.0")
	if list, _ := e.st.Q().AssetsOfRelease(ctx, rel.ID); len(list) != 1 || list[0].SourceArtifactID != "" {
		t.Fatal("nothing partial on failure")
	}

	// tag moved: skipped
	run3 := e.tagRun(t, "v2.0.0", snapPublish, map[string]string{"a.tar.gz": "AAA"})
	if err := e.s.AttachRun(ctx, run3.ID); err != nil {
		t.Fatal(err)
	}
	if o := e.outcome(t, run3); o.Status != AttachSkipped {
		t.Fatalf("missing/moved tag is skipped: %+v", o)
	}

	// non-tag triggers are ignored entirely
	run4 := e.tagRun(t, "v3.0.0", snapPublish, map[string]string{"a.tar.gz": "AAA"})
	run4.Trigger = "schedule"
	if IsTagRun(run4) {
		t.Fatal("schedule Runs never release")
	}
	run4.Trigger, run4.PRID = "tag", "pr1"
	if IsTagRun(run4) {
		t.Fatal("pull request Runs never release")
	}
	run4.PRID, run4.HeadRepoID = "", "other"
	if IsTagRun(run4) {
		t.Fatal("fork Runs never release")
	}
}

func TestAttachBasenameCollisionFails(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_ = e.s.Engine.UpdateRef(e.repo.OwnerID, e.repo.ID, "refs/tags/v0.2.0", "", e.sha)
	snap := `{"model":{"release":{"assets":["packages/**/*.tar.gz"],"draft":true}}}`
	run := e.tagRun(t, "v0.2.0", snap, map[string]string{"x/a.tar.gz": "1", "y/a.tar.gz": "2"})
	if err := e.s.AttachRun(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	if o := e.outcome(t, run); o.Status != AttachFailed || o.ReleaseID != "" {
		t.Fatalf("%+v", o)
	}
	if _, err := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v0.2.0"); err == nil {
		t.Fatal("no Release is created by a failed attach")
	}
	if items, _ := e.s.Blobs.List(ctx, "releases/"); len(items) != 0 {
		t.Fatalf("staged blobs removed: %v", items)
	}
}

func TestSplitAndRenderGlobs(t *testing.T) {
	if a, f, ok := SplitGlob("packages/*.tar.gz"); !ok || a != "packages" || f != "*.tar.gz" {
		t.Fatal(a, f, ok)
	}
	for _, bad := range []string{"*.tar.gz", "/x", "pkg/"} {
		if _, _, ok := SplitGlob(bad); ok {
			t.Errorf("%q is malformed", bad)
		}
	}
	got, err := RenderGlobs([]model.Expr{"dist-${ git.tag }/*.zip"}, "v1.2.3", "refs/tags/v1.2.3", "abc")
	if err != nil || got[0] != "dist-v1.2.3/*.zip" {
		t.Fatal(got, err)
	}
}
