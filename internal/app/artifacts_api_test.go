package app

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func TestArtifactsAndCachesAPI(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	bl := blob.NewLocal(t.TempDir())
	e.dep.Backend = &runsvc.Backend{Service: e.dep.Runs, Blobs: bl}
	putFile(t, e, base, ".clawhammer/pipeline.yaml", manualPipeline, "", "", ck, csrf)
	if w := e.do("POST", base+"/pipelines/pipeline/runs", map[string]any{}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	ctx := context.Background()
	q := e.dep.Store.Q()
	repo, _ := q.RepoByPath(ctx, "sarah", "site")
	run, _ := q.RunByNumber(ctx, repo.ID, 1)
	jobs, _ := q.JobsOfRun(ctx, run.ID)
	now := time.Now()
	exp := now.Add(time.Hour)
	_, _ = bl.PutStream(ctx, "artifacts/x/dist.tar.zst", bytes.NewReader([]byte("ZSTDBYTES")), 9)
	a := &store.ArtifactRow{RepoID: repo.ID, RunID: run.ID, JobID: jobs[0].ID, Name: "dist", BlobKey: "artifacts/x/dist.tar.zst", Size: 9, SHA256: "h", FileCount: 2, ExpiresAt: &exp}
	if err := q.InsertArtifact(ctx, a, now); err != nil {
		t.Fatal(err)
	}

	w := e.do("GET", base+"/runs/1/artifacts", nil, ck, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"name":"dist"`) || !strings.Contains(w.Body.String(), `"job_key":"a"`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	// signed-in readers download (attachment, streamed through the server)
	d := e.do("GET", "/api/v1/artifacts/"+a.ID+"/download", nil, ck, "")
	if d.Code != 200 || d.Body.String() != "ZSTDBYTES" || !strings.Contains(d.Header().Get("Content-Disposition"), `attachment; filename="dist.tar.zst"`) {
		t.Fatalf("%d %q %v", d.Code, d.Body.String(), d.Header())
	}
	// anonymous callers never download, even for a public Repository
	if d := e.do("GET", "/api/v1/artifacts/"+a.ID+"/download", nil, "", ""); d.Code == 200 {
		t.Fatal("anonymous download must be refused")
	}
	if d := e.do("GET", "/api/v1/artifacts/nope/download", nil, ck, ""); d.Code != 404 {
		t.Fatalf("unknown id: %d", d.Code)
	}
	// expired artifacts are 410
	_ = q.MarkArtifactExpired(ctx, a.ID)
	if d := e.do("GET", "/api/v1/artifacts/"+a.ID+"/download", nil, ck, ""); d.Code != 410 {
		t.Fatalf("expired: %d", d.Code)
	}

	// caches: admin list with usage, delete one, delete all
	_, _ = bl.PutStream(ctx, "caches/c1", strings.NewReader("12345"), 5)
	_ = q.InsertCache(ctx, &store.CacheRow{RepoID: repo.ID, Scope: "refs/heads/main", Key: "k1", Version: "v", Size: 5, BlobKey: "caches/c1"}, now)
	_ = q.InsertCache(ctx, &store.CacheRow{RepoID: repo.ID, Scope: "refs/heads/main", Key: "k2", Version: "v", Size: 7, BlobKey: "caches/c2"}, now)
	l := e.do("GET", base+"/caches", nil, ck, "").json()
	if l["used_bytes"] != float64(12) || len(l["caches"].([]any)) != 2 || l["quota_bytes"].(float64) <= 0 {
		t.Fatalf("%v", l)
	}
	first := l["caches"].([]any)[0].(map[string]any)["id"].(string)
	if w := e.do("DELETE", base+"/caches/"+first, nil, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := e.do("DELETE", base+"/caches", nil, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if rows, _ := q.ListCaches(ctx, repo.ID); len(rows) != 0 {
		t.Fatal("delete all")
	}
	if _, err := bl.Stat(ctx, "caches/c1"); err == nil {
		t.Fatal("blob must be deleted with the entry")
	}
	if w := e.do("GET", base+"/caches", nil, "", ""); w.Code == 200 {
		t.Fatal("anonymous cache list")
	}
}
