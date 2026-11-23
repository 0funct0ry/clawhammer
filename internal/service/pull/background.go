package pull

import (
	"context"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Enqueue schedules a mergeability recomputation for a Pull Request. The work runs on one
// background goroutine; duplicate requests are cheap because a result for stale tips is
// discarded by the store.
func (s *Service) Enqueue(issueID string) {
	s.once.Do(func() {
		s.queue = make(chan string, 1024)
		go func() {
			for id := range s.queue {
				s.Recheck(context.Background(), id)
				s.wg.Done()
			}
		}()
	})
	s.wg.Add(1)
	select {
	case s.queue <- issueID:
	default:
		s.wg.Done() // queue full: the next read of an unknown PR enqueues it again
	}
}

// Wait blocks until every queued recomputation has finished (tests).
func (s *Service) Wait() { s.wg.Wait() }

// Recheck computes the mergeability of one Pull Request in memory and stores it.
func (s *Service) Recheck(ctx context.Context, issueID string) {
	q := s.Store.Q()
	i, err := q.IssueByID(ctx, issueID)
	if err != nil || i.Pull == nil || i.State != domain.IssueOpen {
		return
	}
	p := i.Pull
	r, err := q.RepoByID(ctx, p.HeadRepoID)
	if err != nil {
		return
	}
	res, mb, err := s.Engine.Mergeability(r.OwnerID, r.ID, p.BaseSHA, p.HeadSHA)
	if err != nil {
		s.logErr("mergeability failed", "pull", issueID, "err", err)
		return
	}
	state, reason := domain.MergeClean, ""
	conf := make([]domain.PullConflict, 0, len(res.Conflicts))
	for _, c := range res.Conflicts {
		conf = append(conf, domain.PullConflict{Path: c.Path, Kind: c.Kind, Base: c.Base, Ours: c.Ours, Theirs: c.Theirs})
	}
	switch {
	case res.Unknown:
		state, reason = domain.MergeUnknown, res.Reason
	case len(conf) > 0:
		state = domain.MergeConflict
	}
	_, err = s.Store.Q().SetPullMergeability(ctx, issueID, p.HeadSHA, p.BaseSHA, state, reason, mb, conf)
	if err != nil {
		s.logErr("storing mergeability failed", "pull", issueID, "err", err)
	}
}

// RefsMoved implements repo.RefsHook: open Pull Requests follow their head and base
// branches, and their mergeability is recomputed.
func (s *Service) RefsMoved(ctx context.Context, r *domain.Repo, actorID string, cmds []gitengine.Command) {
	for _, c := range cmds {
		if c.IsDelete() || !strings.HasPrefix(c.Ref, "refs/heads/") {
			continue
		}
		branch := strings.TrimPrefix(c.Ref, "refs/heads/")
		var affected []*domain.Issue
		heads, err := s.Store.Q().OpenPullsByHead(ctx, r.ID, branch)
		if err != nil {
			s.logErr("loading pulls by head failed", "err", err)
			continue
		}
		bases, err := s.Store.Q().OpenPullsByBase(ctx, r.ID, branch)
		if err != nil {
			s.logErr("loading pulls by base failed", "err", err)
			continue
		}
		affected = append(heads, bases...)
		seen := map[string]bool{}
		for _, i := range affected {
			if seen[i.ID] {
				continue
			}
			seen[i.ID] = true
			head, base := i.Pull.HeadSHA, i.Pull.BaseSHA
			if i.Pull.HeadRepoID == r.ID && i.Pull.HeadRef == branch {
				head = c.New
			}
			if i.Pull.BaseRef == branch {
				base = c.New
			}
			if head == i.Pull.HeadSHA && base == i.Pull.BaseSHA {
				continue
			}
			headMoved := head != i.Pull.HeadSHA
			err := s.Store.Tx(ctx, func(q *store.Q) error {
				if err := q.UpdatePullBranches(ctx, i.ID, head, base); err != nil {
					return err
				}
				if headMoved {
					if err := s.timeline(ctx, q, i, domain.Person{ID: actorID}, map[string]any{"type": "head_updated", "from": i.Pull.HeadSHA, "to": head}); err != nil {
						return err
					}
					return s.emit(ctx, q, r, actorID, "pull.updated", i, map[string]any{"head_sha": head})
				}
				return nil
			})
			if err != nil {
				s.logErr("updating pull tips failed", "pull", i.ID, "err", err)
				continue
			}
			if headMoved && s.Protect != nil {
				s.Protect.OnHeadMoved(ctx, r, i)
			}
			if headMoved && s.Reviews != nil {
				s.Reviews.OnHeadMoved(ctx, r, i, i.Pull.HeadSHA, head)
			}
			s.Enqueue(i.ID)
		}
	}
}
