package migration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	gclient "github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/migrate/engine"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/service/secrets"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const (
	maxWarnings      = 200
	credentialKeep   = 7 * 24 * time.Hour
	progressInterval = time.Second
)

// Progress is stored as JSON in migrations.progress.
type Progress map[string]struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// tracker records phase progress and warnings for one run.
type tracker struct {
	s     *Service
	m     *store.MigrationRow
	mu    sync.Mutex
	prog  Progress
	warns []string
	extra int
	last  time.Time
}

func (t *tracker) warn(msg string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.warns) >= maxWarnings {
		t.extra++
		return
	}
	t.warns = append(t.warns, scrub(msg, ""))
}

func (t *tracker) progress(ctx context.Context, phase string, done, total int) {
	t.mu.Lock()
	t.prog[phase] = struct {
		Done  int `json:"done"`
		Total int `json:"total"`
	}{done, total}
	now := t.s.Now()
	if now.Sub(t.last) < progressInterval {
		t.mu.Unlock()
		return
	}
	t.last = now
	t.mu.Unlock()
	t.flush(ctx, phase)
}

func (t *tracker) flush(ctx context.Context, phase string) {
	t.mu.Lock()
	pb, _ := json.Marshal(t.prog)
	wb, _ := json.Marshal(t.warns)
	count := len(t.warns) + t.extra
	t.mu.Unlock()
	_ = t.s.Store.Tx(ctx, func(q *store.Q) error {
		return q.UpdateMigrationProgress(ctx, t.m.ID, phase, string(pb), string(wb), count)
	})
}

// Run is the worker loop: it resumes interrupted migrations at start and then claims queued ones
// (FIFO, at most Cfg.MaxConcurrent at a time) until ctx ends.
func (s *Service) Run(ctx context.Context) {
	_, _ = s.Store.Q().RequeueRunningMigrations(ctx)
	tk := time.NewTicker(2 * time.Second)
	defer tk.Stop()
	for {
		s.drain(ctx)
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-tk.C:
		}
	}
}

func (s *Service) drain(ctx context.Context) {
	for ctx.Err() == nil {
		s.mu.Lock()
		full := s.running >= max(1, s.Cfg.MaxConcurrent)
		s.mu.Unlock()
		if full {
			return
		}
		m, err := s.Store.Q().ClaimMigration(ctx, s.Now())
		if err != nil || m == nil {
			return
		}
		s.mu.Lock()
		s.running++
		s.mu.Unlock()
		go func() {
			s.execute(ctx, m)
			s.mu.Lock()
			s.running--
			s.mu.Unlock()
			s.kick()
		}()
	}
}

func (s *Service) execute(parent context.Context, m *store.MigrationRow) {
	d := s.Cfg.MaxDuration
	if d <= 0 {
		d = 24 * time.Hour
	}
	ctx, cancel := context.WithTimeout(parent, d)
	s.mu.Lock()
	s.cancels[m.ID] = cancel
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		delete(s.cancels, m.ID)
		s.mu.Unlock()
	}()
	q := s.Store.Q()
	r, err := q.RepoByID(ctx, m.RepoID)
	if err != nil { // the Repository was deleted mid-migration
		_ = s.Store.Tx(parent, func(q *store.Q) error {
			return q.FinishMigration(parent, m.ID, store.MigCancelled, "repository deleted", s.Now())
		})
		return
	}
	t := &tracker{s: s, m: m, prog: Progress{}}
	_ = json.Unmarshal([]byte(m.Progress), &t.prog)
	_ = json.Unmarshal([]byte(m.Warnings), &t.warns)
	s.event(ctx, "migration.started", m, map[string]any{"migration": m.ID})
	err = s.pipeline(ctx, m, r, t)
	if cur, e := s.Store.Q().MigrationByID(parent, m.ID); e == nil && cur.Status == store.MigCancelled {
		return // Cancel already did the bookkeeping
	}
	if err != nil {
		s.fail(parent, m, r, t, err)
		return
	}
	s.complete(parent, m, r, t)
}

func (s *Service) token(ctx context.Context, m *store.MigrationRow, r *domain.Repo) string {
	if m.CredentialSecretID == "" {
		return ""
	}
	v, ok := s.Secrets.RevealPurpose(ctx, secretsScope(r), m.CredentialSecretID, "mirror")
	if !ok || v == "-" {
		return ""
	}
	return v
}

func (s *Service) gitNet(token, user string) gclient.Net {
	g := s.guard()
	return gclient.Net{HTTP: g.Client(time.Hour, 3), Dial: g.DialContext, Username: user, Token: token}
}

// pipeline runs the phases (D6): git data, metadata, pull-request heads, finish work.
func (s *Service) pipeline(ctx context.Context, m *store.MigrationRow, r *domain.Repo, t *tracker) error {
	token := s.token(ctx, m, r)
	src, err := s.NewProvider(provider.Config{Kind: m.Provider, WebURL: m.SourceURL, Token: token, HTTP: s.guard().Client(30*time.Second, 3)})
	if err != nil {
		return err
	}
	var items []string
	_ = json.Unmarshal([]byte(m.Items), &items)
	want := map[string]bool{}
	for _, it := range items {
		want[it] = true
	}
	if err := s.gitPhase(ctx, m, r, src, token, t); err != nil {
		return err
	}
	if len(want) > 0 {
		authors, _ := s.Store.Q().MigrationAuthors(ctx, m.ID)
		run := engine.New(s.Store, engine.Run{MigrationID: m.ID, RepoID: r.ID, Source: src, Items: want, Authors: authors, Now: s.Now,
			Progress: func(ph string, d, tot int) { t.progress(ctx, ph, d, tot) }, Warn: t.warn})
		if err := run.Execute(ctx); err != nil {
			return err
		}
		if want[engine.ItemPulls] {
			s.fetchPullHeads(ctx, m, r, token, t)
		}
		if want["releases"] {
			s.importReleases(ctx, m, r, src, authors, t)
		}
	}
	t.flush(ctx, "finish")
	return nil
}

func (s *Service) cloneURL(ctx context.Context, m *store.MigrationRow, src provider.Provider) string {
	if m.Provider == provider.Git {
		c, _, _ := provider.NormalizeGitURL(m.SourceURL)
		return c
	}
	if info, err := src.Info(ctx); err == nil && info.CloneURL != "" {
		return info.CloneURL
	}
	return strings.TrimSuffix(m.SourceURL, "/") + ".git"
}

func (s *Service) gitPhase(ctx context.Context, m *store.MigrationRow, r *domain.Repo, src provider.Provider, token string, t *tracker) error {
	if strings.HasPrefix(s.cloneURL(ctx, m, src), "ssh://") {
		return domain.Err(domain.ErrInvalid, "remote.url.ssh", "migration needs an HTTPS URL; use a Mirror for SSH remotes")
	}
	url := s.cloneURL(ctx, m, src)
	netw := s.gitNet(token, m.Username)
	refs, head, err := gclient.RemoteRefs(ctx, url, netw)
	if err != nil {
		return fmt.Errorf("reading the source's refs: %w", err)
	}
	t.progress(ctx, "git", 0, len(refs))
	if len(refs) == 0 { // an empty source is fine
		return nil
	}
	dir := s.Engine.Reader(r.OwnerID, r.ID).Path
	fctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var tooLarge bool
	if s.Cfg.MaxFetchSize > 0 {
		go func() {
			tk := time.NewTicker(time.Second)
			defer tk.Stop()
			for {
				select {
				case <-fctx.Done():
					return
				case <-tk.C:
					if s.Engine.DiskSize(r.OwnerID, r.ID) > s.Cfg.MaxFetchSize {
						tooLarge = true
						cancel()
						return
					}
				}
			}
		}()
	}
	specs := []string{"+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*"}
	res, err := gclient.MirrorFetch(fctx, dir, url, netw, specs, false, "refs/heads/", "refs/tags/")
	if tooLarge {
		return domain.Err(domain.ErrTooLarge, "migration.too_large", "the source is larger than mirrors.max_fetch_size")
	}
	if err != nil {
		return fmt.Errorf("fetching the source: %w", err)
	}
	t.progress(ctx, "git", len(refs), len(refs))
	var tips []string
	for _, c := range append(res.Added, res.Updated...) {
		tips = append(tips, c.New)
	}
	if err := s.Repos.IndexTips(ctx, r, tips); err != nil {
		return err
	}
	branch := gclient.PickDefaultBranch(head, refs)
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if branch != "" && branch != r.DefaultBranch {
			if err := s.Engine.SetHead(r.OwnerID, r.ID, branch); err != nil {
				return err
			}
			if err := q.UpdateRepo(ctx, r.ID, r.Description, branch, r.Visibility, s.Now()); err != nil {
				return err
			}
		}
		return q.MarkPushed(ctx, r.ID, s.Engine.DiskSize(r.OwnerID, r.ID), s.Now())
	})
}

// fetchPullHeads fetches refs/pull/N/head for imported PRs in batches so their stored SHAs stay
// reachable; refs the provider no longer advertises are counted in one warning.
func (s *Service) fetchPullHeads(ctx context.Context, m *store.MigrationRow, r *domain.Repo, token string, t *tracker) {
	prs, err := s.Store.Q().MigrationItemMap(ctx, m.ID, "pr")
	if err != nil || len(prs) == 0 {
		return
	}
	src, err := s.NewProvider(provider.Config{Kind: m.Provider, WebURL: m.SourceURL, Token: token, HTTP: s.guard().Client(30*time.Second, 3)})
	if err != nil {
		return
	}
	url, netw := s.cloneURL(ctx, m, src), s.gitNet(token, m.Username)
	refs, _, err := gclient.RemoteRefs(ctx, url, netw)
	if err != nil {
		t.warn("pull request heads not fetched: " + scrub(err.Error(), token))
		return
	}
	var specs []string
	missing := 0
	nums := make([]int, 0, len(prs))
	for n := range prs {
		i, _ := strconv.Atoi(n)
		nums = append(nums, i)
	}
	sort.Ints(nums)
	for _, n := range nums {
		ref := fmt.Sprintf("refs/pull/%d/head", n)
		if _, ok := refs[ref]; ok {
			specs = append(specs, fmt.Sprintf("+%s:%s", ref, ref))
		} else {
			missing++
		}
	}
	dir := s.Engine.Reader(r.OwnerID, r.ID).Path
	for i := 0; i < len(specs); i += 100 {
		j := min(i+100, len(specs))
		if _, err := gclient.MirrorFetch(ctx, dir, url, netw, specs[i:j], false, "refs/pull/"); err != nil {
			t.warn("pull request heads partly not fetched: " + scrub(err.Error(), token))
		}
		t.progress(ctx, "pull_heads", j, len(specs))
	}
	if missing > 0 {
		t.warn(fmt.Sprintf("%d pull request head refs are no longer advertised by the source; those PRs keep their stored SHAs", missing))
	}
}

func (s *Service) complete(ctx context.Context, m *store.MigrationRow, r *domain.Repo, t *tracker) {
	if s.AfterImport != nil {
		if err := s.AfterImport(ctx, m, r); err != nil {
			s.fail(ctx, m, r, t, err)
			return
		}
	}
	t.flush(ctx, "finish")
	now := s.Now()
	_ = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.SetRepoMigrationState(ctx, r.ID, "none"); err != nil {
			return err
		}
		if err := q.FinishMigration(ctx, m.ID, store.MigCompleted, "", now); err != nil {
			return err
		}
		if err := q.InsertEvent(ctx, "repo.created", r.OwnerID, r.ID, m.RequestedBy, map[string]any{}, now); err != nil {
			return err
		}
		return q.InsertEvent(ctx, "migration.completed", r.OwnerID, r.ID, m.RequestedBy, map[string]any{"migration": m.ID, "warnings": len(t.warns) + t.extra}, now)
	})
	s.dropCredential(ctx, m, r)
	s.Repos.PipelineReindex(ctx, r)
	if s.OnFinish != nil {
		if cur, err := s.Store.Q().MigrationByID(ctx, m.ID); err == nil {
			s.OnFinish(ctx, cur)
		}
	}
}

func (s *Service) fail(ctx context.Context, m *store.MigrationRow, r *domain.Repo, t *tracker, cause error) {
	msg := scrub(cause.Error(), s.token(ctx, m, r))
	now := s.Now()
	t.flush(ctx, "failed")
	_ = s.Store.Tx(ctx, func(q *store.Q) error {
		_ = q.SetRepoMigrationState(ctx, r.ID, "failed")
		if err := q.FinishMigration(ctx, m.ID, store.MigFailed, msg, now); err != nil {
			return err
		}
		return q.InsertEvent(ctx, "migration.failed", r.OwnerID, r.ID, m.RequestedBy, map[string]any{"migration": m.ID, "error": msg}, now)
	})
	if s.Log != nil {
		s.Log.Warn("migration failed", "migration", m.ID, "err", msg)
	}
	if s.OnFinish != nil { // the credential is kept so Retry works
		if cur, err := s.Store.Q().MigrationByID(ctx, m.ID); err == nil {
			s.OnFinish(ctx, cur)
		}
	}
}

func (s *Service) event(ctx context.Context, typ string, m *store.MigrationRow, payload map[string]any) {
	_ = s.Store.Tx(ctx, func(q *store.Q) error {
		return q.InsertEvent(ctx, typ, m.OwnerID, m.RepoID, m.RequestedBy, payload, s.Now())
	})
}

func secretsScope(r *domain.Repo) secrets.Scope {
	return secrets.Scope{Kind: store.ScopeRepo, ID: r.ID, Label: r.Name}
}

func (s *Service) dropCredential(ctx context.Context, m *store.MigrationRow, r *domain.Repo) {
	if m.CredentialSecretID == "" {
		return
	}
	err := s.Secrets.DeleteSecretPurpose(ctx, m.RequestedBy, secretsScope(r), m.CredentialSecretID, "mirror")
	if err == nil || errors.Is(err, domain.ErrNotFound) {
		_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.SetMigrationCredential(ctx, m.ID, "") })
	}
}

// importReleases copies the source's Releases and their assets. It is idempotent (each Release and asset is
// recorded as a migration item) and best effort: a Release or asset that cannot be imported becomes a warning.
// A Release whose tag did not come with the history is imported as a draft.
func (s *Service) importReleases(ctx context.Context, m *store.MigrationRow, r *domain.Repo, src provider.Provider, authors map[string]string, t *tracker) {
	if s.Releases == nil {
		t.warn("Releases are not imported: the Release service is unavailable")
		return
	}
	ghost, _ := s.Store.Q().EnsureGhost(ctx, s.Now())
	done := 0
	err := src.Releases(ctx, func(batch []provider.Release) error {
		for _, rel := range batch {
			if err := ctx.Err(); err != nil {
				return err
			}
			key := strconv.FormatInt(rel.ID, 10)
			if rel.ID == 0 {
				key = rel.Tag
			}
			author := authors[strings.ToLower(rel.Author.Login)]
			if author == "" {
				author = ghost
			}
			created := rel.Created
			if created.IsZero() {
				created = s.Now()
			}
			var pub *time.Time
			if !rel.Published.IsZero() {
				p := rel.Published
				pub = &p
			}
			id, _ := s.Store.Q().MigrationItemLocal(ctx, m.ID, "release", key)
			if id == "" {
				newID, _, err := s.Releases.Import(ctx, r, store.ImportedRelease{Tag: rel.Tag, TargetRef: rel.Target, Title: rel.Title, Notes: rel.Notes, Draft: rel.Draft,
					Prerelease: rel.Prerelease, AuthorID: author, Created: created, Published: pub,
					Provenance: store.Provenance{Author: rel.Author.Login, AuthorID: rel.Author.ID, AuthorURL: rel.Author.URL, Provider: src.Kind()}})
				if err != nil {
					t.warn("Release " + rel.Tag + " was not imported: " + scrub(err.Error(), ""))
					continue
				}
				id = newID
				_ = s.Store.Tx(ctx, func(q *store.Q) error {
					return q.PutMigrationItem(ctx, store.MigrationItem{MigrationID: m.ID, Kind: "release", RemoteID: key, LocalID: id})
				})
			}
			for _, a := range rel.Assets {
				akey := strconv.FormatInt(a.ID, 10)
				if have, _ := s.Store.Q().MigrationItemLocal(ctx, m.ID, "release_asset", akey); have != "" {
					continue
				}
				if err := s.importAsset(ctx, m, r, src, rel.Tag, a, akey); err != nil {
					t.warn("Asset " + a.Name + " of Release " + rel.Tag + " was not imported: " + scrub(err.Error(), ""))
				}
			}
			done++
			t.progress(ctx, "releases", done, -1)
		}
		return nil
	})
	if err != nil {
		t.warn("Releases could not be read from the source: " + scrub(err.Error(), ""))
	}
}

func (s *Service) importAsset(ctx context.Context, m *store.MigrationRow, r *domain.Repo, src provider.Provider, tag string, a provider.Asset, key string) error {
	body, err := src.Download(ctx, a)
	if err != nil {
		return err
	}
	defer body.Close()
	if err := s.Releases.ImportAsset(ctx, r, tag, a.Name, a.ContentType, a.Size, body, m.RequestedBy); err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		return q.PutMigrationItem(ctx, store.MigrationItem{MigrationID: m.ID, Kind: "release_asset", RemoteID: key, LocalID: tag + "/" + a.Name})
	})
}
