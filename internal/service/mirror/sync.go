package mirror

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	gclient "github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const (
	syncTimeout  = time.Hour
	failedAfter  = 3 // consecutive failures before the mirror_failed notification
	maxErrBytes  = 2048
	maxListedRef = 50
	zeroSHA      = "0000000000000000000000000000000000000000"
)

// Result is the outcome of one sync, stored in mirrors.last_result.
type Result struct {
	Added    int      `json:"added"`
	Updated  int      `json:"updated"`
	Deleted  int      `json:"deleted"`
	Rejected int      `json:"rejected"`
	Warnings int      `json:"warnings,omitempty"` // metadata items skipped with a warning
	Refs     []string `json:"refs,omitempty"`     // changed refs (capped)
	Rejects  []string `json:"rejects,omitempty"`  // per-ref rejections (push Mirrors)
}

// Changed reports whether any ref moved.
func (r *Result) Changed() bool { return r.Added+r.Updated+r.Deleted > 0 }

func scrub(s, token string) string {
	if token != "" {
		s = strings.ReplaceAll(s, token, "***")
	}
	if len(s) > maxErrBytes {
		s = s[:maxErrBytes]
	}
	return s
}

// backoff is the delay after the n-th consecutive failure: min(interval or 24 h, 5 min × 2^n).
func backoff(n, interval int) time.Duration {
	limit := 24 * time.Hour
	if interval > 0 {
		limit = time.Duration(interval) * time.Second
	}
	d := 5 * time.Minute
	for i := 0; i < n && d < limit; i++ {
		d *= 2
	}
	return min(d, limit)
}

// SyncOne claims and runs one Mirror's sync. A Mirror that another worker holds is skipped.
func (s *Service) SyncOne(ctx context.Context, id string) error {
	q := s.Store.Q()
	m, err := q.MirrorByID(ctx, id)
	if err != nil {
		return err
	}
	r, err := q.RepoByID(ctx, m.RepoID)
	if err != nil {
		return err
	}
	if ok, err := q.ClaimMirror(ctx, m.ID, s.Now()); err != nil || !ok {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, syncTimeout)
	defer cancel()
	start := s.Now()
	token := s.token(ctx, m, r)
	var res *Result
	switch m.Direction {
	case store.MirrorPull:
		res, err = s.syncPull(ctx, m, r, token)
		if err == nil && m.SyncMetadata && m.Provider != provider.Git {
			w, merr := s.syncMetadata(ctx, m, r, token)
			res.Warnings = w
			err = merr
		}
	case store.MirrorPush:
		res, err = s.syncPush(ctx, m, r, token)
	default:
		err = fmt.Errorf("unsupported direction %s", m.Direction)
	}
	s.finish(ctx, m, r, res, scrubErr(err, token), start)
	return nil
}

func scrubErr(err error, token string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", scrub(err.Error(), token))
}

func (s *Service) token(ctx context.Context, m *store.MirrorRow, r *domain.Repo) string {
	if m.CredentialSecretID == "" {
		return ""
	}
	v, _ := s.Secrets.RevealPurpose(ctx, scope(r), m.CredentialSecretID, "mirror")
	return v
}

// net builds the guarded transport. For an ssh:// remote the Mirror's Secret is the private key
// (the host key is pinned on first use); otherwise it is the HTTP token.
func (s *Service) net(m *store.MirrorRow, secret string) gclient.Net {
	g := s.guard()
	if strings.HasPrefix(m.RemoteURL, "ssh://") {
		id := m.ID
		return gclient.Net{Dial: g.DialContext, SSH: &gclient.SSHAuth{Key: []byte(secret), User: m.Username, KnownHost: m.SSHHostKey,
			OnNewHost: func(fp string) {
				_ = s.Store.Tx(context.Background(), func(q *store.Q) error { return q.SetMirrorHostKey(context.Background(), id, fp) })
			}}}
	}
	return gclient.Net{HTTP: g.Client(syncTimeout, 3), Dial: g.DialContext, Username: m.Username, Token: secret}
}

// syncPush pushes every branch and tag with force (and prunes remote refs the Repository no
// longer has when the Mirror says so). A per-ref rejection fails the sync but the refs that did
// land are still reported.
func (s *Service) syncPush(ctx context.Context, m *store.MirrorRow, r *domain.Repo, secret string) (*Result, error) {
	res := &Result{}
	dir := s.Engine.Reader(r.OwnerID, r.ID).Path
	specs := []string{"+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*"}
	rr, err := gclient.MirrorPush(ctx, dir, m.RemoteURL, s.net(m, secret), specs, m.Prune)
	for _, group := range [][]gclient.RefChange{rr.Added, rr.Updated, rr.Deleted} {
		for _, c := range group {
			if len(res.Refs) < maxListedRef {
				res.Refs = append(res.Refs, c.Ref)
			}
		}
	}
	res.Added, res.Updated, res.Deleted = len(rr.Added), len(rr.Updated), len(rr.Deleted)
	if err != nil {
		res.Rejected = 1
		res.Rejects = []string{scrub(err.Error(), secret)}
		return res, fmt.Errorf("pushing: %w", err)
	}
	return res, nil
}

// syncPull fetches heads and tags with force and prune under the Repository's ref lock, never
// refs/pull/*. The first sync takes the remote HEAD as default branch; later changes of the remote
// default branch are followed. Moved refs become `push` Events from the system actor.
func (s *Service) syncPull(ctx context.Context, m *store.MirrorRow, r *domain.Repo, token string) (*Result, error) {
	netw := s.net(m, token)
	refs, head, err := gclient.RemoteRefs(ctx, m.RemoteURL, netw)
	if err != nil {
		return nil, fmt.Errorf("reading the remote's refs: %w", err)
	}
	res := &Result{}
	if len(refs) == 0 {
		return res, nil
	}
	unlock := s.Engine.Reader(r.OwnerID, r.ID).Lock()
	defer unlock()
	fctx, cancel := context.WithCancel(ctx)
	defer cancel()
	tooLarge := make(chan struct{})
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
						close(tooLarge)
						cancel()
						return
					}
				}
			}
		}()
	}
	dir := s.Engine.Reader(r.OwnerID, r.ID).Path
	specs := []string{"+refs/heads/*:refs/heads/*", "+refs/tags/*:refs/tags/*"}
	rr, err := gclient.MirrorFetch(fctx, dir, m.RemoteURL, netw, specs, true, "refs/heads/", "refs/tags/")
	select {
	case <-tooLarge:
		return nil, fmt.Errorf("the remote is larger than mirrors.max_fetch_size")
	default:
	}
	if err != nil {
		return nil, fmt.Errorf("fetching: %w", err)
	}
	var cmds []gitengine.Command
	add := func(c gclient.RefChange) {
		cmds = append(cmds, gitengine.Command{Ref: c.Ref, Old: orZero(c.Old), New: orZero(c.New)})
		if len(res.Refs) < maxListedRef {
			res.Refs = append(res.Refs, c.Ref)
		}
	}
	for _, c := range rr.Added {
		add(c)
	}
	for _, c := range rr.Updated {
		add(c)
	}
	for _, c := range rr.Deleted {
		add(c)
	}
	res.Added, res.Updated, res.Deleted = len(rr.Added), len(rr.Updated), len(rr.Deleted)
	if want := gclient.PickDefaultBranch(head, refs); want != "" && want != r.DefaultBranch && (m.LastSyncAt == nil || head != "") {
		if err := s.Engine.SetHead(r.OwnerID, r.ID, want); err != nil {
			return nil, err
		}
		if err := s.Store.Tx(ctx, func(q *store.Q) error {
			return q.UpdateRepo(ctx, r.ID, r.Description, want, r.Visibility, s.Now())
		}); err != nil {
			return nil, err
		}
		r.DefaultBranch = want
	}
	if len(cmds) > 0 {
		s.Repos.RecordRefs(ctx, r, "", cmds) // index, size, `push` and tag Events (system actor)
		s.Repos.PipelineReindex(ctx, r)
	}
	return res, nil
}

func orZero(s string) string {
	if s == "" {
		return zeroSHA
	}
	return s
}

// finish records the outcome, schedules the next sync and emits mirror.* Events.
func (s *Service) finish(ctx context.Context, m *store.MirrorRow, r *domain.Repo, res *Result, syncErr error, started time.Time) {
	now := s.Now()
	dur := now.Sub(started)
	ctx = context.WithoutCancel(ctx)
	if res == nil {
		res = &Result{}
	}
	rb, _ := json.Marshal(res)
	if syncErr == nil {
		var next *time.Time
		if m.Interval > 0 {
			n := now.Add(time.Duration(m.Interval) * time.Second)
			next = &n
		}
		recovered := m.ConsecutiveFailures > 0
		_ = s.Store.Tx(ctx, func(q *store.Q) error {
			if err := q.FinishMirrorSync(ctx, m.ID, true, "", string(rb), dur, next, now); err != nil {
				return err
			}
			if res.Changed() || recovered {
				return q.InsertEvent(ctx, "mirror.synced", r.OwnerID, r.ID, "", map[string]any{"mirror": m.ID, "direction": m.Direction, "added": res.Added, "updated": res.Updated, "deleted": res.Deleted, "recovered": recovered}, now)
			}
			return nil
		})
		return
	}
	failures := m.ConsecutiveFailures + 1
	next := now.Add(backoff(failures, m.Interval))
	msg := scrub(syncErr.Error(), "")
	_ = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.FinishMirrorSync(ctx, m.ID, false, msg, string(rb), dur, &next, now); err != nil {
			return err
		}
		if m.ConsecutiveFailures == 0 { // the transition to failed
			return q.InsertEvent(ctx, "mirror.failed", r.OwnerID, r.ID, "", map[string]any{"mirror": m.ID, "direction": m.Direction, "error": msg, "failures": failures}, now)
		}
		return nil
	})
	if s.Log != nil {
		s.Log.Warn("mirror sync failed", "mirror", m.ID, "failures", failures, "err", msg)
	}
	if failures == failedAfter && s.OnFailed != nil {
		cur, err := s.Store.Q().MirrorByID(ctx, m.ID)
		if err == nil {
			s.OnFailed(ctx, cur, r)
		}
	}
}
