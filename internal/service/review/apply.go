package review

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func (s *Service) identity(ctx context.Context, q *store.Q, id string) gitengine.Sig {
	u, err := q.UserByID(ctx, id)
	if err != nil {
		return gitengine.Sig{Name: "unknown", Email: "unknown@localhost", When: s.Now()}
	}
	name := u.DisplayName
	if name == "" {
		name = u.Username
	}
	return gitengine.Sig{Name: name, Email: u.Email, When: s.Now()}
}

// ApplySuggestions commits the ```suggestion``` blocks of the given comments to the head
// branch as one commit. The author or someone with write access may apply; each suggester
// other than the committer is credited with a Co-authored-by trailer. Objects only: no
// working tree is involved, and the branch moves with compare-and-swap.
func (s *Service) ApplySuggestions(ctx context.Context, actor *store.UserRow, r *domain.Repo, number int, commentIDs []string) (string, error) {
	i, err := s.loadWritable(ctx, actor, r, number)
	if err != nil {
		return "", err
	}
	if actor.ID != i.Author.ID && !s.Access.Can(ctx, actor, r, access.Write) {
		return "", denied("review.apply_denied", "only the author or someone with write access can apply suggestions")
	}
	if i.Pull.HeadRepoID != r.ID {
		return "", invalid("review.fork_head", "suggestions cannot be applied to a fork's branch yet")
	}
	if len(commentIDs) == 0 {
		return "", invalid("review.no_suggestions", "choose at least one suggestion")
	}
	q := s.Store.Q()
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	byFile := map[string][]Edit{}
	var comments []*domain.ReviewComment
	suggesters := map[string]gitengine.Sig{}
	seen := map[string]bool{}
	for _, id := range commentIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		c, err := q.ReviewCommentByID(ctx, id)
		if err != nil || c.IssueID != i.ID || (c.Pending && c.Author.ID != actor.ID) {
			return "", notFound("review.comment_not_found", "review comment not found")
		}
		lines, ok := Suggestion(c.Body)
		switch {
		case c.Pending:
			return "", conflict("review.pending", "submit the review before applying its suggestions")
		case !ok:
			return "", invalid("review.not_a_suggestion", "that comment has no suggestion")
		case c.Applied:
			return "", conflict("review.already_applied", "that suggestion was already applied")
		case c.Outdated || c.Side != "right":
			return "", conflict("review.outdated", "that suggestion is outdated")
		case c.Resolved:
			return "", conflict("review.resolved", "that thread is resolved")
		}
		start := c.StartLine
		if start == 0 {
			start = c.Line
		}
		byFile[c.Path] = append(byFile[c.Path], Edit{Start: start, End: c.Line, Lines: lines})
		comments = append(comments, c)
		suggesters[c.Author.ID] = s.identity(ctx, q, c.Author.ID)
	}
	edits := map[string][]byte{}
	paths := make([]string, 0, len(byFile))
	for p := range byFile {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		b, err := rd.Blob(i.Pull.HeadSHA, p, 8<<20)
		if err != nil || b.Binary || b.Truncated {
			return "", conflict("review.stale", "could not read "+p+" at the head of the branch")
		}
		out, err := ApplyEdits(string(b.Content), byFile[p])
		if err != nil {
			if errors.Is(err, ErrOverlap) {
				return "", conflict("review.overlap", "suggestions in "+p+" overlap; apply them separately")
			}
			return "", conflict("review.stale", p+": "+err.Error())
		}
		edits[p] = []byte(out)
	}
	committer := s.identity(ctx, q, actor.ID)
	var msg strings.Builder
	if len(comments) == 1 {
		msg.WriteString("Apply suggestion from code review")
	} else {
		fmt.Fprintf(&msg, "Apply %d suggestions from code review", len(comments))
	}
	var trailers []string
	for _, sig := range suggesters {
		if sig.Email != committer.Email {
			trailers = append(trailers, fmt.Sprintf("Co-authored-by: %s <%s>", sig.Name, sig.Email))
		}
	}
	sort.Strings(trailers)
	if len(trailers) > 0 {
		msg.WriteString("\n\n" + strings.Join(trailers, "\n"))
	}
	msg.WriteString("\n")
	head := i.Pull.HeadSHA
	tip, _, err := rd.ResolveRev("refs/heads/" + i.Pull.HeadRef)
	if err != nil || tip != head {
		return "", conflict("review.stale", "the branch moved; reload and try again")
	}
	if s.Protect != nil {
		if err := s.Protect.CheckDirectWrite(ctx, r, actor.ID, i.Pull.HeadRef); err != nil {
			return "", err
		}
	}
	sha, err := s.Engine.CommitFiles(r.OwnerID, r.ID, head, edits, committer, committer, msg.String())
	if err != nil {
		return "", err
	}
	if err := s.Engine.UpdateRef(r.OwnerID, r.ID, "refs/heads/"+i.Pull.HeadRef, head, sha); err != nil {
		if errors.Is(err, gitengine.ErrRefMoved) {
			return "", conflict("review.stale", "the branch moved; reload and try again")
		}
		return "", err
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		for _, c := range comments {
			if err := q.MarkCommentApplied(ctx, c.ID); err != nil {
				return err
			}
			if err := q.SetThreadResolved(ctx, c.ID, actor.ID, true); err != nil {
				return err
			}
		}
		return s.timeline(ctx, q, i, personOf(actor), map[string]any{"type": "suggestions_applied", "count": len(comments), "sha": sha})
	})
	if err != nil {
		s.logErr("recording applied suggestions failed", "pull", i.ID, "err", err)
	}
	s.Repos.PushAccepted(ctx, r, actor.ID, []gitengine.Command{{Ref: "refs/heads/" + i.Pull.HeadRef, Old: head, New: sha}})
	return sha, nil
}
