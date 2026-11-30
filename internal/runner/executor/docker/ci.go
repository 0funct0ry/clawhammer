package docker

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/0funct0ry/clawhammer/internal/runner/ci"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

// restoreCaches downloads each hit or partial cache and extracts it into the (not yet started)
// container at "/". Failures never fail the Job; they are logged and recorded as "error".
func (e *Executor) restoreCaches(ctx context.Context, st ci.Storage, ctr string, p *proto.JobPayload, say func(string, ...any)) []proto.CacheResult {
	return RestoreCaches(ctx, p, st != nil, func(c context.Context, key string) (int64, error) { return e.restoreOne(c, st, ctr, key) }, say)
}

// RestoreCaches resolves each planned cache: a miss is logged, a hit or partial hit is restored
// through restore (which returns the compressed size). Failures never fail the Job; they are
// logged and recorded as "error". Shared by the container and shell executors.
func RestoreCaches(ctx context.Context, p *proto.JobPayload, haveStorage bool, restore func(ctx context.Context, blobKey string) (int64, error), say func(string, ...any)) []proto.CacheResult {
	var out []proto.CacheResult
	for _, c := range p.Caches {
		r := proto.CacheResult{Key: c.Key, MatchedKey: c.MatchedKey, Result: c.Result}
		switch {
		case c.RestoreKey == "":
			say("Cache miss for key %s", c.Key)
		case !haveStorage:
			r.Result = "error"
			say("Cache %s skipped: no storage configured", c.Key)
		default:
			n, err := restore(ctx, c.RestoreKey)
			if err != nil {
				r.Result = "error"
				say("Cache restore failed for key %s: %v", c.Key, err)
			} else {
				r.SizeBytes = n
				if c.Result == "hit" {
					say("Cache restored from key %s", c.MatchedKey)
				} else {
					say("Cache restored from partial match %s (wanted %s)", c.MatchedKey, c.Key)
				}
			}
		}
		out = append(out, r)
	}
	return out
}

func (e *Executor) restoreOne(ctx context.Context, st ci.Storage, ctr, blobKey string) (int64, error) {
	rc, err := st.Open(ctx, blobKey, 0, -1)
	if err != nil {
		return 0, err
	}
	defer rc.Close()
	cr := &countReader{r: rc}
	tr, err := ci.Decompress(cr)
	if err != nil {
		return 0, err
	}
	defer tr.Close()
	if err := e.C.PutArchive(ctx, ctr, "/", tr); err != nil {
		return 0, err
	}
	return cr.n, nil
}

type countReader struct {
	r io.Reader
	n int64
}

func (c *countReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// whenMatches decides whether an Artifact uploads for the Job outcome.
func whenMatches(when, conclusion string) bool {
	switch when {
	case "always":
		return true
	case "failure":
		return conclusion == "failure"
	default:
		return conclusion == "success"
	}
}

// finishCI uploads Artifacts and saves caches after the Steps, then reports cache results.
// Nothing here can change the Job's result. A timed-out Job's container is gone, so it is skipped.
func (e *Executor) finishCI(p *proto.JobPayload, ctr string, res proto.Result, results []proto.CacheResult, sink Sink, say func(string, ...any)) {
	fetch := func(c context.Context, path string) (io.ReadCloser, error) { return e.C.GetArchive(c, ctr, path) }
	FinishCI(p, fetch, ci.StorageFor(sink, e.Cfg.Storage), res, results, sink, say)
}

// FinishCI uploads Artifacts and saves caches after the Steps using fetch to read files, then
// reports the cache results. Shared by the container and shell executors.
func FinishCI(p *proto.JobPayload, fetch ci.ArchiveFunc, storage ci.Storage, res proto.Result, results []proto.CacheResult, sink Sink, say func(string, ...any)) {
	cs, _ := sink.(CISink)
	if cs == nil {
		return
	}
	if res.Infrastructure || res.Conclusion == "timed_out" {
		cs.CacheResults(results)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	collectReports(ctx, p, fetch, sink, cs)
	if storage == nil {
		if len(p.Artifacts) > 0 || len(p.Caches) > 0 {
			say("artifacts and caches are unavailable: no storage configured")
		}
		cs.CacheResults(results)
		return
	}
	for _, a := range p.Artifacts {
		if !whenMatches(a.When, res.Conclusion) {
			continue
		}
		if a.MaxBytes < 0 {
			say("artifact %q: quota exceeded", a.Name)
			continue
		}
		u, ok, err := ci.Upload(ctx, storage, a.BlobKey, func(w io.Writer) (ci.Result, error) {
			return ci.Collect(ctx, fetch, a.Paths, ci.RelWorkspace, a.MaxBytes, w)
		})
		switch {
		case err == ci.ErrLimit:
			say("artifact %q: quota exceeded (limit %d bytes)", a.Name, a.MaxBytes)
		case err != nil:
			say("artifact %q: upload failed: %v", a.Name, err)
		case !ok:
			say("artifact %q: no files matched", a.Name)
		default:
			if err := cs.Artifact(proto.ArtifactReport{Name: a.Name, BlobKey: a.BlobKey, Size: u.Size, SHA256: u.SHA256, FileCount: u.Files}); err != nil {
				say("artifact %q: not accepted: %v", a.Name, err)
				_ = storage.Delete(ctx, a.BlobKey)
			} else {
				say("artifact %q uploaded (%d files, %d bytes)", a.Name, u.Files, u.Size)
			}
		}
	}
	for i, c := range p.Caches {
		if c.SaveKey == "" || res.Conclusion != "success" {
			continue
		}
		u, ok, err := ci.Upload(ctx, storage, c.SaveKey, func(w io.Writer) (ci.Result, error) {
			return ci.Collect(ctx, fetch, c.Paths, ci.Absolute, c.MaxBytes, w)
		})
		switch {
		case err == ci.ErrLimit:
			say("cache %q: larger than the per-entry limit, not saved", c.Key)
		case err != nil:
			results[i].Result = "error"
			say("cache %q: save failed: %v", c.Key, err)
		case !ok:
			say("cache %q: no files matched, nothing saved", c.Key)
		default:
			if err := cs.CacheCommit(proto.CacheCommit{Key: c.Key, Version: c.Version, BlobKey: c.SaveKey, Size: u.Size, SHA256: u.SHA256}); err != nil {
				say("cache %q: %v", c.Key, err)
			} else {
				say("cache saved for key %s (%d bytes)", c.Key, u.Size)
				results[i].SizeBytes = u.Size
			}
		}
	}
	cs.CacheResults(results)
}

// collectReports reads the Job's report files and ships them raw (before Artifacts; never changes the result).
// Notices go to the "Collect reports" log section (step -3).
func collectReports(ctx context.Context, p *proto.JobPayload, fetch ci.ArchiveFunc, sink Sink, cs CISink) {
	rs, _ := cs.(ReportSink)
	if rs == nil || len(p.Reports) == 0 {
		return
	}
	say := func(f string, a ...any) { sink.Line(-3, "stdout", fmt.Sprintf(f, a...)) }
	var out []proto.ReportFile
	for _, r := range p.Reports {
		files, notices, missing, err := ci.CollectFiles(ctx, fetch, []string{r.Path})
		for _, n := range notices {
			say("%s", n)
		}
		if err != nil {
			say("report %s: %v", r.Path, err)
			continue
		}
		for _, f := range files {
			out = append(out, proto.ReportFile{Format: r.Format, Path: f.Path, StepIndex: -1, Data: f.Data})
			say("report %s (%s, %d bytes)", f.Path, r.Format, len(f.Data))
		}
		for _, m := range missing {
			out = append(out, proto.ReportFile{Format: r.Format, Path: m, StepIndex: -1, Missing: true})
			say("report %s: not found", m)
		}
	}
	if len(out) == 0 {
		return
	}
	if err := rs.Reports(out); err != nil {
		say("reports were not accepted by the server (older server?): %v", err)
	}
}
