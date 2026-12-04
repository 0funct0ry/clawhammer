package release

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/glob"
	"github.com/0funct0ry/clawhammer/internal/pipeline/expr"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/runner/ci"
	"github.com/0funct0ry/clawhammer/internal/semver"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Run release outcomes (run_releases.status).
const (
	AttachOK      = "ok"
	AttachFailed  = "failed"
	AttachSkipped = "skipped"
)

// MaxAttachFiles bounds the files one Run can attach.
const MaxAttachFiles = 100

// DecodeRelease reads the `release` key out of a Run's frozen snapshot (nil when absent).
func DecodeRelease(specSnapshot string) *model.Release {
	var sn struct {
		Model struct {
			Release *model.Release `json:"release"`
		} `json:"model"`
	}
	if json.Unmarshal([]byte(specSnapshot), &sn) != nil {
		return nil
	}
	return sn.Model.Release
}

// IsTagRun reports whether a Run may finalise a Release: a tag push or a manual dispatch at a tag
// ref; never schedule, webhook, pull-request or fork-PR Runs.
func IsTagRun(r *store.Run) bool {
	return strings.HasPrefix(r.Ref, "refs/tags/") && (r.Trigger == "tag" || r.Trigger == "manual") &&
		r.PRID == "" && (r.HeadRepoID == "" || r.HeadRepoID == r.RepoID)
}

// RenderGlobs renders the ${ } templates of release.assets with the Run's context (git.tag).
func RenderGlobs(globs []model.Expr, tag, ref, sha string) ([]string, error) {
	env := &expr.Env{Ctx: map[string]any{"git": map[string]any{"ref": ref, "tag": tag, "branch": "", "sha": sha}}}
	var out []string
	for _, g := range globs {
		t, e := expr.ParseTemplate(string(g))
		if e != nil {
			return nil, fmt.Errorf("bad asset glob %q", g)
		}
		s, e := t.Render(env)
		if e != nil {
			return nil, fmt.Errorf("bad asset glob %q", g)
		}
		out = append(out, s)
	}
	return out, nil
}

// SplitGlob splits "<artifact-glob>/<path-glob>" at the first slash. A pattern without a slash is malformed.
func SplitGlob(p string) (art, file string, ok bool) { return glob.SplitAsset(p) }

type staged struct {
	id, name, key, sha, artifactID string
	size                           int64
}

type infraError struct{ error }

func (e infraError) Unwrap() error { return e.error }

// AttachRun finalises the Release of one tag Run (M17 R7). It never changes the Run's conclusion.
// Retried by the caller only for infrastructure errors.
func (s *Service) AttachRun(ctx context.Context, runID string) error {
	q := s.Store.Q()
	run, err := q.RunByID(ctx, runID)
	if err != nil {
		return err
	}
	rel := DecodeRelease(run.SpecSnapshot)
	if rel == nil || run.Status != store.RunCompleted || run.Conclusion != store.ConclSuccess || !IsTagRun(run) {
		return nil
	}
	repo, err := q.RepoByID(ctx, run.RepoID)
	if err != nil {
		return err
	}
	record := func(status, msg string, relID string, n int) error {
		return s.Store.Tx(ctx, func(q *store.Q) error {
			return q.UpsertRunRelease(ctx, &store.RunReleaseRow{RunID: run.ID, RepoID: run.RepoID, ReleaseID: relID, Status: status, Message: msg, AssetsAttached: n}, s.now())
		})
	}
	if repo.IsArchived {
		return record(AttachSkipped, "the Repository is archived", "", 0)
	}
	if f, err := s.Repos.Features(ctx, repo); err == nil && !f.Releases {
		return record(AttachSkipped, "Releases are switched off for this Repository", "", 0)
	}
	tag := strings.TrimPrefix(run.Ref, "refs/tags/")
	if cur, ok := s.tagSHA(repo, tag); !ok || cur != run.SHA {
		return record(AttachSkipped, "the tag moved since this Run started", "", 0)
	}
	globs, err := RenderGlobs(rel.Assets, tag, run.Ref, run.SHA)
	if err != nil {
		return record(AttachFailed, err.Error(), "", 0)
	}
	stagedAssets, err := s.stage(ctx, repo, run, globs)
	if err != nil {
		var ie infraError
		if errors.As(err, &ie) {
			return err // the caller retries
		}
		return record(AttachFailed, err.Error(), "", 0)
	}
	cleanup := func() {
		for _, a := range stagedAssets {
			_ = s.Blobs.Delete(context.WithoutCancel(ctx), a.key)
		}
	}
	var relRow *store.ReleaseRow
	var oldKeys []string
	publish := false
	now := s.now()
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		var err error
		relRow, err = q.ReleaseByTag(ctx, repo.ID, tag)
		created := false
		if err != nil {
			if !isNotFoundErr(err) {
				return err
			}
			relRow = &store.ReleaseRow{RepoID: repo.ID, Tag: tag, Title: tag, Draft: true, LatestMode: LatestAuto, CreatedVia: "pipeline",
				SourceRunID: run.ID, TargetSHA: run.SHA, AuthorKind: "system"}
			if v, ok := semver.Parse(tag); ok && v.Prerelease() {
				relRow.Prerelease = true
			}
			if u, err := q.UserByID(ctx, run.TriggerActorID); err == nil && run.TriggerActorID != "" {
				relRow.AuthorID, relRow.AuthorKind = u.ID, "user"
			}
			if n, err := s.generateNotes(ctx, repo, NotesInput{Tag: tag}); err == nil {
				relRow.Notes = n.Body
			}
			if err := q.InsertRelease(ctx, relRow, now); err != nil {
				return err
			}
			created = true
			publish = !rel.Draft
		}
		existing, err := q.AssetsOfRelease(ctx, relRow.ID)
		if err != nil {
			return err
		}
		have := map[string]*store.AssetRow{}
		for _, a := range existing {
			have[a.Name] = a
		}
		total := len(existing)
		for _, a := range stagedAssets {
			if old, ok := have[a.name]; ok {
				if old.SourceArtifactID == "" {
					return domain.Err(domain.ErrConflict, "release.asset_exists", fmt.Sprintf("asset %q exists and was not attached by a Pipeline", a.name))
				}
				oldKeys = append(oldKeys, old.BlobKey)
				if err := q.DeleteAsset(ctx, old.ID); err != nil {
					return err
				}
				total--
			}
			total++
		}
		if total > s.maxAssets() {
			return domain.Err(domain.ErrConflict, "release.too_many_assets", fmt.Sprintf("a Release holds at most %d assets", s.maxAssets()))
		}
		for _, a := range stagedAssets {
			row := &store.AssetRow{ID: a.id, ReleaseID: relRow.ID, Name: a.name, BlobKey: a.key, Size: a.size, SHA256: a.sha,
				State: store.AssetAvailable, SourceArtifactID: a.artifactID}
			if err := q.InsertAsset(ctx, row, now); err != nil {
				return err
			}
		}
		if err := s.audit(ctx, q, nil, "release.attach", relRow, now); err != nil {
			return err
		}
		if created && publish {
			if _, err := s.publishInTx(ctx, q, nil, repo, relRow, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		cleanup()
		var de *domain.Error
		if errors.As(err, &de) {
			return record(AttachFailed, de.Msg, "", 0)
		}
		return infraError{err}
	}
	for _, k := range oldKeys {
		_ = s.Blobs.Delete(ctx, k)
	}
	if publish && s.OnPublish != nil {
		s.OnPublish(ctx, repo, relRow)
	}
	msg := fmt.Sprintf("attached %d file(s)", len(stagedAssets))
	if len(stagedAssets) == 0 {
		msg = "no files matched release.assets"
	}
	return record(AttachOK, msg, relRow.ID, len(stagedAssets))
}

func isNotFoundErr(err error) bool { return errors.Is(err, domain.ErrNotFound) }

// stage copies every matching file out of the Run's Artifacts into assets' blob keys.
// Any problem aborts and removes what was staged (nothing partial).
func (s *Service) stage(ctx context.Context, repo *domain.Repo, run *store.Run, globs []string) (out []*staged, err error) {
	var all []*staged // out is reset by a failing return, so cleanup tracks its own list
	defer func() {
		if err != nil {
			for _, a := range all {
				_ = s.Blobs.Delete(context.WithoutCancel(ctx), a.key)
			}
		}
	}()
	type pat struct{ art, file string }
	var pats []pat
	for _, g := range globs {
		a, f, ok := SplitGlob(g)
		if !ok {
			return nil, fmt.Errorf("asset glob %q must look like <artifact>/<path>", g)
		}
		pats = append(pats, pat{a, f})
	}
	arts, err := s.Store.Q().ArtifactsOfRun(ctx, run.ID)
	if err != nil {
		return nil, infraError{err}
	}
	seen := map[string]bool{}
	for _, art := range arts {
		var files []string
		for _, p := range pats {
			if glob.Match(p.art, art.Name) {
				files = append(files, p.file)
			}
		}
		if len(files) == 0 || art.Kind != "file" {
			continue
		}
		if art.Status != store.ArtifactAvailable {
			return nil, fmt.Errorf("artifact %q has expired", art.Name)
		}
		rc, err := s.Blobs.Open(ctx, art.BlobKey, 0, -1)
		if err != nil {
			return nil, fmt.Errorf("artifact %q is not available", art.Name)
		}
		tr, derr := ci.Decompress(rc)
		if derr != nil {
			rc.Close()
			return nil, infraError{derr}
		}
		trd := tar.NewReader(tr)
		for {
			h, err := trd.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				tr.Close()
				rc.Close()
				return nil, fmt.Errorf("artifact %q is unreadable", art.Name)
			}
			if h.Typeflag != tar.TypeReg {
				continue
			}
			rel := strings.TrimPrefix(path.Clean("/"+h.Name), "/")
			matched := false
			for _, f := range files {
				if glob.Match(f, rel) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			name := path.Base(rel)
			if !ValidAssetName(name) {
				tr.Close()
				rc.Close()
				return nil, fmt.Errorf("file %q has an invalid asset name", rel)
			}
			if seen[name] {
				tr.Close()
				rc.Close()
				return nil, fmt.Errorf("two files would be attached as %q", name)
			}
			if len(out) >= MaxAttachFiles {
				tr.Close()
				rc.Close()
				return nil, fmt.Errorf("more than %d files match release.assets", MaxAttachFiles)
			}
			if h.Size > s.maxAsset() {
				tr.Close()
				rc.Close()
				return nil, fmt.Errorf("file %q exceeds the asset size limit", rel)
			}
			seen[name] = true
			id := domain.NewID()
			key := AssetKey(repo.ID, "run-"+run.ID, id)
			hs := sha256.New()
			lr := &limitedHash{r: trd, h: hs, max: s.maxAsset()}
			size, perr := s.Blobs.PutStream(ctx, key, lr, h.Size)
			if perr != nil {
				tr.Close()
				rc.Close()
				if errors.Is(perr, errTooBig) {
					return nil, fmt.Errorf("file %q exceeds the asset size limit", rel)
				}
				return nil, infraError{perr}
			}
			st := &staged{id: id, name: name, key: key, sha: hex.EncodeToString(hs.Sum(nil)), artifactID: art.ID, size: size}
			out, all = append(out, st), append(all, st)
		}
		tr.Close()
		rc.Close()
	}
	return out, nil
}

// AttachWithRetry runs AttachRun, retrying infrastructure errors three times with backoff.
func (s *Service) AttachWithRetry(ctx context.Context, runID string, backoff []time.Duration) error {
	var err error
	for i := 0; ; i++ {
		if err = s.AttachRun(ctx, runID); err == nil {
			return nil
		}
		var ie infraError
		if !errors.As(err, &ie) || i >= len(backoff) {
			return err
		}
		select {
		case <-time.After(backoff[i]):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// Reconcile finishes attaches missed by a restart: successful tag Runs of the last week without an outcome.
func (s *Service) Reconcile(ctx context.Context) {
	runs, err := s.Store.Q().RunsNeedingRelease(ctx, s.now().Add(-7*24*time.Hour), 100)
	if err != nil {
		return
	}
	for _, r := range runs {
		if DecodeRelease(r.SpecSnapshot) == nil {
			continue
		}
		_ = s.AttachWithRetry(ctx, r.ID, []time.Duration{time.Second, 4 * time.Second, 16 * time.Second})
	}
}
