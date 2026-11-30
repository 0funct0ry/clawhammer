package run

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// CILimits are the Artifact and cache quotas and retention (ELABORATION §5, §6).
type CILimits struct {
	MaxArtifactBytes, ArtifactQuota int64
	MaxCacheBytes, CacheQuota       int64
	ArtifactRetention               time.Duration
	CacheRetention                  time.Duration
}

// DefaultCILimits returns the documented defaults.
func DefaultCILimits() CILimits {
	return CILimits{MaxArtifactBytes: 1 << 30, ArtifactQuota: 2 << 30, MaxCacheBytes: 1 << 30, CacheQuota: 2 << 30, ArtifactRetention: 14 * 24 * time.Hour, CacheRetention: 7 * 24 * time.Hour}
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// SanitizeName maps an Artifact name to its blob file name.
func SanitizeName(s string) string {
	s = unsafeName.ReplaceAllString(s, "_")
	if s == "" || s == "." || s == ".." {
		return "_"
	}
	return s
}

// repoFiles implements expr.Files over the Repository tree at one commit (M12 limits apply in expr).
type repoFiles struct {
	rd  *gitengine.Reader
	sha string
}

func (f repoFiles) List() ([]string, error) { return f.rd.Files(f.sha, 10001) }
func (f repoFiles) Read(p string) ([]byte, error) {
	b, err := f.rd.Blob(f.sha, p, 64<<20)
	return b.Content, err
}

// cacheScope is the scope a Run writes to; the PR base branch scope is read-only fallback.
func cacheScope(r *store.Run, ev plan.Event) (own string, base string) {
	if ev.PR != nil {
		return fmt.Sprintf("pr:%d", ev.PR.Number), "refs/heads/" + ev.PR.Base
	}
	return r.Ref, ""
}

func cacheVersion(paths []string) string {
	p := append([]string(nil), paths...)
	sort.Strings(p)
	h := sha256.Sum256([]byte(strings.Join(p, "\x00")))
	return hex.EncodeToString(h[:8])
}

// planCI resolves the Job's Artifacts and caches for the claim payload.
func (b *Backend) planCI(ctx context.Context, repo *domain.Repo, r *store.Run, j *store.Job, sp ExecSpec, ev plan.Event, rc map[string]any) ([]proto.ArtifactSpec, []proto.CachePlan, []string) {
	if len(sp.Artifacts) == 0 && len(sp.Cache) == 0 {
		return nil, nil, nil
	}
	lim := b.limits()
	q := b.Store.Q()
	var notices []string
	var files repoFilesIface
	if b.Engine != nil {
		files = repoFiles{b.Engine.Reader(repo.OwnerID, repo.ID), r.SHA}
	}
	render := func(s string) string {
		out, _, err := plan.RenderFiles(s, rc, files)
		if err != nil {
			return s
		}
		return out
	}

	var arts []proto.ArtifactSpec
	used := map[string]int{}
	remaining := int64(-1)
	if lim.ArtifactQuota > 0 {
		have, _ := q.RepoArtifactBytes(ctx, repo.ID)
		remaining = lim.ArtifactQuota - have
	}
	for _, a := range sp.Artifacts {
		name := render(a.Name)
		san := SanitizeName(name)
		if n := used[san]; n > 0 {
			used[san]++
			san = fmt.Sprintf("%s-%d", san, n+1)
		} else {
			used[san] = 1
		}
		when := a.When
		if when == "" {
			when = "success"
		}
		max := lim.MaxArtifactBytes
		if remaining >= 0 && (max == 0 || remaining < max) {
			max = remaining
			if max <= 0 {
				max = -1
			}
		}
		arts = append(arts, proto.ArtifactSpec{Name: name, Paths: a.Paths, When: when, BlobKey: fmt.Sprintf("artifacts/%s/%s/%s.tar.zst", r.ID, j.ID, san), MaxBytes: max})
	}

	var caches []proto.CachePlan
	own, base := cacheScope(r, ev)
	scopes := []string{own}
	if base != "" {
		scopes = append(scopes, base)
	}
	if repo.DefaultBranch != "" && "refs/heads/"+repo.DefaultBranch != own && "refs/heads/"+repo.DefaultBranch != base {
		scopes = append(scopes, "refs/heads/"+repo.DefaultBranch)
	}
	for _, c := range sp.Cache {
		key := render(c.Key)
		if key == "" || len(key) > 512 || len(c.RestoreKeys) > 8 {
			notices = append(notices, "cache entry ignored: key must be 1-512 bytes and at most 8 restore_keys")
			continue
		}
		var rks []string
		for _, k := range c.RestoreKeys {
			rks = append(rks, render(k))
		}
		ver := cacheVersion(c.Paths)
		plan1 := proto.CachePlan{Key: key, Version: ver, Paths: c.Paths, Result: "miss", MaxBytes: lim.MaxCacheBytes}
		var hit *store.CacheRow
	scan:
		for _, sc := range scopes {
			if row, err := q.FindCache(ctx, repo.ID, sc, key, ver); err == nil {
				hit, plan1.Result = row, "hit"
				break scan
			}
			for _, pre := range rks {
				if row, err := q.FindCachePrefix(ctx, repo.ID, sc, pre, ver); err == nil {
					hit, plan1.Result = row, "partial"
					break scan
				}
			}
		}
		if hit != nil {
			plan1.MatchedKey, plan1.RestoreKey = hit.Key, hit.BlobKey
			_ = q.TouchCache(ctx, hit.ID, b.Now())
		}
		if plan1.Result != "hit" {
			plan1.SaveKey = fmt.Sprintf("caches/%s/%s.tar.zst", repo.ID, domain.NewID())
		}
		caches = append(caches, plan1)
	}
	return arts, caches, notices
}

type repoFilesIface = interface {
	List() ([]string, error)
	Read(path string) ([]byte, error)
}

func (b *Backend) jobRepo(ctx context.Context, jobID string) (*store.Job, *store.Run, error) {
	q := b.Store.Q()
	j, err := q.JobByID(ctx, jobID)
	if err != nil {
		return nil, nil, err
	}
	r, err := q.RunByID(ctx, j.RunID)
	return j, r, err
}

// ReportArtifact implements proto.Server: verify the uploaded object and record it.
func (b *Backend) ReportArtifact(ctx context.Context, jobID string, a proto.ArtifactReport) error {
	j, r, err := b.jobRepo(ctx, jobID)
	if err != nil {
		return err
	}
	if b.Blobs == nil {
		return fmt.Errorf("no blob store")
	}
	if !strings.HasPrefix(a.BlobKey, "artifacts/"+r.ID+"/"+j.ID+"/") {
		return domain.Err(domain.ErrInvalid, "artifact.key", "artifact key does not belong to this Job")
	}
	lim := b.limits()
	size, err := b.Blobs.Stat(ctx, a.BlobKey)
	if err != nil {
		return domain.Err(domain.ErrInvalid, "artifact.missing", "the uploaded artifact object was not found")
	}
	drop := func(code, msg string) error {
		_ = b.Blobs.Delete(ctx, a.BlobKey)
		return domain.Err(domain.ErrConflict, code, msg)
	}
	if size != a.Size {
		return drop("artifact.size", "uploaded size does not match the report")
	}
	if lim.MaxArtifactBytes > 0 && size > lim.MaxArtifactBytes {
		return drop("artifact.too_large", "artifact exceeds pipelines.max_artifact_bytes")
	}
	q := b.Store.Q()
	if lim.ArtifactQuota > 0 {
		if have, _ := q.RepoArtifactBytes(ctx, r.RepoID); have+size > lim.ArtifactQuota {
			return drop("artifact.quota", "Repository artifact quota exceeded")
		}
	}
	ret := lim.ArtifactRetention
	var sp ExecSpec
	_ = json.Unmarshal([]byte(j.Spec), &sp)
	for _, d := range sp.Artifacts {
		if SanitizeName(d.Name) == strings.TrimSuffix(a.BlobKey[strings.LastIndex(a.BlobKey, "/")+1:], ".tar.zst") && d.Expire != "" {
			if dd, err := model.ParseDuration(d.Expire); err == nil && dd.D > 0 {
				ret = dd.D
			}
		}
	}
	var exp *time.Time
	if ret > 0 {
		t := b.Now().Add(ret)
		exp = &t
	}
	row := &store.ArtifactRow{RepoID: r.RepoID, RunID: r.ID, JobID: j.ID, Name: a.Name, BlobKey: a.BlobKey, Size: size, SHA256: a.SHA256, FileCount: a.FileCount, ExpiresAt: exp}
	if err := q.InsertArtifact(ctx, row, b.Now()); err != nil {
		if store.IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "artifact.exists", "an artifact with this name already exists for the Job")
		}
		return err
	}
	return nil
}

func (b *Backend) limits() CILimits {
	d := DefaultCILimits()
	if b.Limits.ArtifactQuota == 0 && b.Limits.CacheQuota == 0 {
		return d
	}
	l := b.Limits
	if l.ArtifactRetention == 0 {
		l.ArtifactRetention = d.ArtifactRetention
	}
	if l.CacheRetention == 0 {
		l.CacheRetention = d.CacheRetention
	}
	return l
}

// CommitCache implements proto.Server: record the entry or discard the object when it lost a race.
func (b *Backend) CommitCache(ctx context.Context, jobID string, c proto.CacheCommit) error {
	j, r, err := b.jobRepo(ctx, jobID)
	if err != nil {
		return err
	}
	_ = j
	if b.Blobs == nil {
		return fmt.Errorf("no blob store")
	}
	if !strings.HasPrefix(c.BlobKey, "caches/"+r.RepoID+"/") {
		return domain.Err(domain.ErrInvalid, "cache.key", "cache key does not belong to this Repository")
	}
	var ev struct {
		Event plan.Event `json:"event"`
	}
	_ = json.Unmarshal([]byte(r.SpecSnapshot), &ev)
	scope, _ := cacheScope(r, ev.Event)
	lim := b.limits()
	size, err := b.Blobs.Stat(ctx, c.BlobKey)
	if err != nil {
		return domain.Err(domain.ErrInvalid, "cache.missing", "the uploaded cache object was not found")
	}
	if size != c.Size || (lim.MaxCacheBytes > 0 && size > lim.MaxCacheBytes) {
		_ = b.Blobs.Delete(ctx, c.BlobKey)
		return domain.Err(domain.ErrConflict, "cache.size", "cache size mismatch or above the per-entry limit")
	}
	q := b.Store.Q()
	row := &store.CacheRow{RepoID: r.RepoID, Scope: scope, Key: c.Key, Version: c.Version, Size: size, SHA256: c.SHA256, BlobKey: c.BlobKey}
	if err := q.InsertCache(ctx, row, b.Now()); err != nil {
		_ = b.Blobs.Delete(ctx, c.BlobKey)
		if store.IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "cache.exists", "cache already exists")
		}
		return err
	}
	return b.EvictCaches(ctx, r.RepoID)
}

// EvictCaches removes least-recently-used entries until the Repository is within its quota.
func (b *Backend) EvictCaches(ctx context.Context, repoID string) error {
	lim := b.limits()
	if lim.CacheQuota <= 0 {
		return nil
	}
	q := b.Store.Q()
	total, err := q.RepoCacheBytes(ctx, repoID)
	if err != nil || total <= lim.CacheQuota {
		return err
	}
	rows, err := q.ListCaches(ctx, repoID) // most recently used first
	if err != nil {
		return err
	}
	for i := len(rows) - 1; i >= 0 && total > lim.CacheQuota; i-- {
		_ = b.Blobs.Delete(ctx, rows[i].BlobKey)
		if err := q.DeleteCacheRow(ctx, rows[i].ID); err != nil {
			return err
		}
		total -= rows[i].Size
	}
	return nil
}

// SetCacheResults implements proto.Server.
func (b *Backend) SetCacheResults(ctx context.Context, jobID string, rs []proto.CacheResult) error {
	js, _ := json.Marshal(rs)
	return b.Store.Q().SetJobCacheResults(ctx, jobID, string(js))
}

// SweepArtifacts deletes expired Artifacts (blob first, then the row flag; resumable).
func (b *Backend) SweepArtifacts(ctx context.Context) (int, error) {
	q := b.Store.Q()
	rows, err := q.ExpiredArtifacts(ctx, b.Now(), 500)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, a := range rows {
		if err := b.Blobs.Delete(ctx, a.BlobKey); err != nil {
			continue
		}
		if err := q.MarkArtifactExpired(ctx, a.ID); err == nil {
			n++
		}
	}
	return n, nil
}

// SweepCaches deletes entries unused for the retention period.
func (b *Backend) SweepCaches(ctx context.Context) (int, error) {
	q := b.Store.Q()
	rows, err := q.StaleCaches(ctx, b.Now().Add(-b.limits().CacheRetention), 500)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, c := range rows {
		if err := b.Blobs.Delete(ctx, c.BlobKey); err != nil && err != blob.ErrNotFound {
			continue
		}
		if err := q.DeleteCacheRow(ctx, c.ID); err == nil {
			n++
		}
	}
	return n, nil
}
