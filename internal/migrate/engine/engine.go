// Package engine imports the metadata of a remote Repository (labels, milestones, Issues, Pull
// Requests, comments, reviews) into an existing local Repository (M18 D6/D7/D8). It is silent by
// construction: it writes through the store's Import* functions only, which never emit Events,
// notifications, Activity rows or Runs. Every object is recorded in migration_items in the same
// transaction as its row, so a re-run (resume) never duplicates.
package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Item kinds a migration can include.
const (
	ItemLabels       = "labels"
	ItemMilestones   = "milestones"
	ItemIssues       = "issues"
	ItemPulls        = "pulls"
	ItemComments     = "comments"
	ItemReviews      = "reviews"
	maxBody          = 1 << 20
	maxTitle         = 255
	maxFailureStreak = 50
)

// Phases in execution order (D6 steps 3–6).
var Phases = []string{ItemLabels, ItemMilestones, ItemIssues, ItemComments, ItemReviews}

// Run is one metadata import.
type Run struct {
	// MigrationID keys the migration_items; a Mirror's metadata sync sets MirrorID instead (items then live
	// in mirror_items) together with Update and Since.
	MigrationID, MirrorID, RepoID string
	// Update makes the run a sync: objects already imported are refreshed, and only those changed
	// since Since are read (zero Since = everything).
	Update  bool
	Since   time.Time
	Source  provider.Provider
	Items   map[string]bool   // item kinds to import
	Authors map[string]string // remote login (lower case) → local principal id
	Now     func() time.Time
	// CommitExists reports whether a commit is in the local Repository (nil = assume yes).
	CommitExists func(sha string) bool
	Progress     func(phase string, done, total int)
	Warn         func(msg string)

	store   *store.Store
	ghost   string
	failed  int
	touched map[string]string // sync mode: PR number → local id of the Pull Requests seen this run
}

func (r *Run) itemLocal(ctx context.Context, q *store.Q, kind, key string) (string, error) {
	if r.MirrorID != "" {
		return q.MirrorItemLocal(ctx, r.MirrorID, kind, key)
	}
	return q.MigrationItemLocal(ctx, r.MigrationID, kind, key)
}

func (r *Run) putItem(ctx context.Context, q *store.Q, it store.MigrationItem) error {
	if r.MirrorID != "" {
		return q.PutMirrorItem(ctx, r.MirrorID, it.Kind, it.RemoteID, it.LocalID)
	}
	it.MigrationID = r.MigrationID
	return q.PutMigrationItem(ctx, it)
}

func (r *Run) itemMap(ctx context.Context, kind string) (map[string]string, error) {
	if r.MirrorID != "" {
		return r.store.Q().MirrorItemMap(ctx, r.MirrorID, kind)
	}
	return r.store.Q().MigrationItemMap(ctx, r.MigrationID, kind)
}

// New prepares a Run on s.
func New(s *store.Store, r Run) *Run {
	r.store = s
	r.touched = map[string]string{}
	if r.Now == nil {
		r.Now = time.Now
	}
	if r.Progress == nil {
		r.Progress = func(string, int, int) {}
	}
	if r.Warn == nil {
		r.Warn = func(string) {}
	}
	return &r
}

// Execute runs the selected phases. A 401/403 from the provider on a phase is fatal; any other
// provider error on a phase is recorded as a warning and the next phase still runs.
func (r *Run) Execute(ctx context.Context) error {
	if err := r.store.Tx(ctx, func(q *store.Q) error {
		id, err := q.EnsureGhost(ctx, r.Now())
		r.ghost = id
		return err
	}); err != nil {
		return err
	}
	for _, ph := range Phases {
		if !r.wants(ph) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		var err error
		switch ph {
		case ItemLabels:
			err = r.labels(ctx)
		case ItemMilestones:
			err = r.milestones(ctx)
		case ItemIssues:
			err = r.issues(ctx)
		case ItemComments:
			err = r.comments(ctx)
		case ItemReviews:
			err = r.reviews(ctx)
		}
		if err == nil || errors.Is(err, provider.ErrUnsupported) {
			continue
		}
		var se *provider.StatusError
		if ctx.Err() != nil || (errors.As(err, &se) && (se.Code == 401 || se.Code == 403)) || r.failed > maxFailureStreak {
			return fmt.Errorf("%s: %w", ph, err)
		}
		r.Warn(fmt.Sprintf("%s import incomplete: %v", ph, err))
	}
	return nil
}

func (r *Run) wants(ph string) bool {
	switch ph {
	case ItemIssues:
		return r.Items[ItemIssues] || r.Items[ItemPulls]
	case ItemComments:
		return r.Items[ItemComments] && (r.Items[ItemIssues] || r.Items[ItemPulls])
	case ItemReviews:
		return r.Items[ItemReviews] && r.Items[ItemPulls]
	}
	return r.Items[ph]
}

func (r *Run) clamp(t time.Time) time.Time {
	if now := r.Now(); t.After(now) {
		return now
	}
	if t.IsZero() {
		return r.Now()
	}
	return t
}

func capText(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-len("… [truncated]")] + "… [truncated]"
}

// author maps a remote user to a local principal (explicit mapping only, never by slug) or the
// ghost, plus the provenance stored on the row.
func (r *Run) author(u provider.User) (string, store.Provenance) {
	prov := store.Provenance{Author: u.Login, AuthorID: u.ID, AuthorURL: u.URL, Provider: r.Source.Kind()}
	if id := r.Authors[strings.ToLower(u.Login)]; id != "" {
		return id, prov
	}
	return r.ghost, prov
}

func (r *Run) labels(ctx context.Context) error {
	done := 0
	return r.Source.Labels(ctx, func(p []provider.Label) error {
		err := r.store.Tx(ctx, func(q *store.Q) error {
			for _, l := range p {
				id, err := q.UpsertImportedLabel(ctx, r.RepoID, l.Name, strings.TrimPrefix(l.Color, "#"), l.Description)
				if err != nil {
					return err
				}
				if err := r.putItem(ctx, q, store.MigrationItem{MigrationID: r.MigrationID, Kind: "label", RemoteID: strings.ToLower(l.Name), LocalID: id}); err != nil {
					return err
				}
			}
			return nil
		})
		done += len(p)
		r.Progress(ItemLabels, done, -1)
		return err
	})
}

func (r *Run) milestones(ctx context.Context) error {
	done := 0
	return r.Source.Milestones(ctx, func(p []provider.Milestone) error {
		err := r.store.Tx(ctx, func(q *store.Q) error {
			for _, m := range p {
				key := strconv.FormatInt(m.ID, 10)
				if have, _ := r.itemLocal(ctx, q, "milestone", key); have != "" {
					continue
				}
				local := &domain.Milestone{ID: domain.NewID(), Title: m.Title, Description: m.Description, DueOn: m.DueOn, State: m.State}
				if local.State != "closed" {
					local.State = "open"
				}
				if ex, err := q.MilestoneByTitle(ctx, r.RepoID, m.Title); err == nil && ex != nil {
					local.ID = ex.ID // reuse by title
				} else if err := q.CreateMilestone(ctx, r.RepoID, local, r.clamp(time.Time{})); err != nil {
					return err
				}
				if err := r.putItem(ctx, q, store.MigrationItem{MigrationID: r.MigrationID, Kind: "milestone", RemoteID: key, LocalID: local.ID}); err != nil {
					return err
				}
			}
			return nil
		})
		done += len(p)
		r.Progress(ItemMilestones, done, -1)
		return err
	})
}

type importedEvent struct {
	Type      string   `json:"type"`
	Provider  string   `json:"provider"`
	URL       string   `json:"url"`
	Number    int      `json:"number"`
	Assignees []string `json:"assignees,omitempty"`
}

func (r *Run) issues(ctx context.Context) error {
	done, maxNumber := 0, 0
	err := r.Source.Issues(ctx, provider.ListOpts{Since: r.Since, Issues: r.Items[ItemIssues], Pull: r.Items[ItemPulls]}, func(p []provider.Issue) error {
		err := r.store.Tx(ctx, func(q *store.Q) error {
			for _, is := range p {
				kind := "issue"
				if is.Pull != nil {
					kind = "pr"
				}
				key := strconv.Itoa(is.Number)
				have, _ := r.itemLocal(ctx, q, kind, key)
				if have != "" && !r.Update {
					continue
				}
				if is.Number > maxNumber {
					maxNumber = is.Number
				}
				authorID, prov := r.author(is.Author)
				ii := &store.ImportedIssue{ID: domain.NewID(), RepoID: r.RepoID, Number: is.Number, Kind: kind,
					Title: capText(is.Title, maxTitle), Body: capText(is.Body, maxBody), State: is.State, StateReason: is.StateReason, AuthorID: authorID,
					Locked: is.Locked, CreatedAt: r.clamp(is.Created), UpdatedAt: r.clamp(is.Updated), Prov: prov}
				if ii.State != "closed" {
					ii.State = "open"
				}
				if ii.State == "closed" {
					c := r.clamp(valueOr(is.Closed, is.Updated))
					ii.ClosedAt = &c
				}
				if is.MilestoneID != 0 {
					ii.MilestoneID, _ = r.itemLocal(ctx, q, "milestone", strconv.FormatInt(is.MilestoneID, 10))
				}
				if pl := is.Pull; pl != nil {
					ii.Pull = r.pull(pl, ii)
				}
				if have != "" { // sync: refresh what the remote may have changed
					ii.ID = have
					if err := q.UpdateImportedIssue(ctx, ii); err != nil {
						return err
					}
					if len(is.Labels) > 0 {
						var ids []string
						for _, name := range is.Labels {
							if id, _ := q.UpsertImportedLabel(ctx, r.RepoID, name, "ededed", ""); id != "" {
								ids = append(ids, id)
							}
						}
						if err := q.SetIssueLabels(ctx, have, ids); err != nil {
							return err
						}
					}
					if kind == "pr" {
						r.touched[key] = have
					}
					if err := q.ReindexIssue(ctx, have); err != nil {
						return err
					}
					continue
				}
				if err := q.ImportIssue(ctx, ii); err != nil {
					r.failed++
					if r.failed > maxFailureStreak {
						return err
					}
					r.Warn(fmt.Sprintf("#%d not imported: %v", is.Number, err))
					continue
				}
				r.failed = 0
				var ids []string
				for _, name := range is.Labels {
					if id, _ := q.UpsertImportedLabel(ctx, r.RepoID, name, "ededed", ""); id != "" {
						ids = append(ids, id)
					}
				}
				if len(ids) > 0 {
					if err := q.SetIssueLabels(ctx, ii.ID, ids); err != nil {
						return err
					}
				}
				var mapped []string
				for _, a := range is.Assignees {
					if id := r.Authors[strings.ToLower(a)]; id != "" {
						mapped = append(mapped, id)
					}
				}
				if len(mapped) > 0 {
					if err := q.SetIssueAssignees(ctx, ii.ID, mapped); err != nil {
						return err
					}
				}
				ev, _ := json.Marshal(importedEvent{Type: "imported", Provider: r.Source.Kind(), URL: is.URL, Number: is.Number, Assignees: unmapped(is.Assignees, r.Authors)})
				if err := q.ImportComment(ctx, domain.NewID(), ii.ID, r.ghost, "", "event", string(ev), ii.CreatedAt, nil, prov); err != nil {
					return err
				}
				if err := q.ReindexIssue(ctx, ii.ID); err != nil {
					return err
				}
				if err := r.putItem(ctx, q, store.MigrationItem{MigrationID: r.MigrationID, Kind: kind, RemoteID: key, LocalID: ii.ID, RemoteNumber: is.Number}); err != nil {
					return err
				}
				if kind == "pr" {
					r.touched[key] = ii.ID
				}
			}
			return nil
		})
		done += len(p)
		r.Progress(ItemIssues, done, -1)
		return err
	})
	if err != nil {
		return err
	}
	// D6.5: the shared counter moves past the highest imported number (gaps stay empty).
	return r.store.Tx(ctx, func(q *store.Q) error {
		if maxNumber == 0 {
			return nil
		}
		return q.SetNextNumber(ctx, r.RepoID, maxNumber+1)
	})
}

func valueOr(t *time.Time, def time.Time) time.Time {
	if t != nil {
		return *t
	}
	return def
}

func unmapped(logins []string, m map[string]string) []string {
	var out []string
	for _, l := range logins {
		if m[strings.ToLower(l)] == "" {
			out = append(out, l)
		}
	}
	return out
}

// pull builds the pull_requests row: SHAs from the remote, the head Repository is this one, and
// an open PR from a fork is imported open but not mergeable (D7).
func (r *Run) pull(pl *provider.Pull, ii *store.ImportedIssue) *store.ImportedPull {
	p := &store.ImportedPull{HeadRepoID: r.RepoID, HeadRef: pl.HeadRef, HeadSHA: pl.HeadSHA, BaseRef: pl.BaseRef, BaseSHA: pl.BaseSHA,
		MergeBase: pl.MergeBase, Draft: pl.Draft, MergeSHA: pl.MergeSHA}
	if pl.Merged {
		ii.State = "closed"
		if pl.MergedAt != nil {
			m := r.clamp(*pl.MergedAt)
			p.MergedAt = &m
		} else {
			p.MergedAt = ii.ClosedAt
		}
		if id := r.Authors[strings.ToLower(pl.MergedBy)]; id != "" {
			p.MergedBy = id
		}
	}
	if ii.State == "open" && pl.Fork {
		p.Reason = "Imported from a fork; its head branch is not in this Repository"
	}
	return p
}

func (r *Run) comments(ctx context.Context) error {
	issues, err := r.numberMap(ctx)
	if err != nil {
		return err
	}
	done := 0
	return r.Source.Comments(ctx, r.Since, func(p []provider.Comment) error {
		err := r.store.Tx(ctx, func(q *store.Q) error {
			for _, c := range p {
				issueID := issues[strconv.Itoa(c.Number)]
				key := strconv.FormatInt(c.ID, 10)
				if issueID == "" {
					continue
				}
				if have, _ := r.itemLocal(ctx, q, "comment", key); have != "" {
					continue
				}
				authorID, prov := r.author(c.Author)
				id := domain.NewID()
				if err := q.ImportComment(ctx, id, issueID, authorID, capText(c.Body, maxBody), "comment", "", r.clamp(c.Created), nil, prov); err != nil {
					return err
				}
				if err := r.putItem(ctx, q, store.MigrationItem{MigrationID: r.MigrationID, Kind: "comment", RemoteID: key, LocalID: id}); err != nil {
					return err
				}
			}
			return nil
		})
		done += len(p)
		r.Progress(ItemComments, done, -1)
		return err
	})
}

// numberMap returns issue/PR number → local id for both kinds.
func (r *Run) numberMap(ctx context.Context) (map[string]string, error) {
	out := map[string]string{}
	for _, k := range []string{"issue", "pr"} {
		m, err := r.itemMap(ctx, k)
		if err != nil {
			return nil, err
		}
		for a, b := range m {
			out[a] = b
		}
	}
	return out, nil
}

func (r *Run) reviews(ctx context.Context) error {
	prs, err := r.itemMap(ctx, "pr")
	if err != nil {
		return err
	}
	if r.Update { // a sync re-reads reviews only of Pull Requests that changed
		prs = r.touched
	}
	done := 0
	for num, issueID := range prs {
		n, _ := strconv.Atoi(num)
		revs, err := r.Source.Reviews(ctx, n)
		if err != nil {
			var se *provider.StatusError
			if errors.As(err, &se) && (se.Code == 401 || se.Code == 403) || ctx.Err() != nil {
				return err
			}
			r.failed++
			r.Warn(fmt.Sprintf("reviews of #%d skipped: %v", n, err))
			if r.failed > maxFailureStreak {
				return err
			}
			continue
		}
		r.failed = 0
		if err := r.store.Tx(ctx, func(q *store.Q) error { return r.importReviews(ctx, q, issueID, revs) }); err != nil {
			return err
		}
		done++
		r.Progress(ItemReviews, done, len(prs))
	}
	return r.repoWideReviewComments(ctx, prs)
}

func (r *Run) importReviews(ctx context.Context, q *store.Q, issueID string, revs []provider.Review) error {
	head := ""
	if is, err := q.IssueByID(ctx, issueID); err == nil && is.Pull != nil {
		head = is.Pull.HeadSHA
	}
	for _, rv := range revs {
		key := strconv.FormatInt(rv.ID, 10)
		if have, _ := r.itemLocal(ctx, q, "review", key); have != "" {
			continue
		}
		authorID, prov := r.author(rv.Author)
		id := domain.NewID()
		if err := q.ImportReview(ctx, id, issueID, authorID, rv.State, capText(rv.Body, maxBody), rv.CommitSHA, r.clamp(rv.SubmittedAt), prov); err != nil {
			return err
		}
		if err := r.putItem(ctx, q, store.MigrationItem{MigrationID: r.MigrationID, Kind: "review", RemoteID: key, LocalID: id}); err != nil {
			return err
		}
		for _, c := range rv.Comments {
			if err := r.importInline(ctx, q, issueID, id, head, c); err != nil {
				return err
			}
		}
	}
	return nil
}

// importInline stores an inline comment, or downgrades it to a regular PR comment with the quoted
// diff hunk when its commit or line is unusable (SPEC §12.1).
func (r *Run) importInline(ctx context.Context, q *store.Q, issueID, reviewID, head string, c provider.ReviewComment) error {
	key := strconv.FormatInt(c.ID, 10)
	if have, _ := r.itemLocal(ctx, q, "review_comment", key); have != "" {
		return nil
	}
	authorID, prov := r.author(c.Author)
	id := domain.NewID()
	usable := c.Path != "" && c.Line > 0 && c.CommitSHA != "" && (r.CommitExists == nil || r.CommitExists(c.CommitSHA))
	if usable {
		rc := &domain.ReviewComment{ID: id, IssueID: issueID, ReviewID: reviewID, Author: domain.Person{ID: authorID}, Path: c.Path, Side: orDefault(c.Side, "RIGHT"),
			Line: c.Line, StartLine: c.StartLine, CommitSHA: c.CommitSHA, Body: capText(c.Body, maxBody), CreatedAt: r.clamp(c.Created)}
		if c.InReplyTo != 0 {
			rc.ParentID, _ = r.itemLocal(ctx, q, "review_comment", strconv.FormatInt(c.InReplyTo, 10))
		}
		if err := q.ImportReviewComment(ctx, rc, head != "" && c.CommitSHA != head, prov); err != nil {
			return err
		}
	} else {
		body := fmt.Sprintf("**%s** on `%s`:\n\n```diff\n%s\n```\n\n%s", "Inline comment", c.Path, c.DiffHunk, c.Body)
		if err := q.ImportComment(ctx, id, issueID, authorID, capText(body, maxBody), "comment", "", r.clamp(c.Created), nil, prov); err != nil {
			return err
		}
	}
	return r.putItem(ctx, q, store.MigrationItem{MigrationID: r.MigrationID, Kind: "review_comment", RemoteID: key, LocalID: id})
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// repoWideReviewComments handles GitHub, which lists inline comments repository-wide.
func (r *Run) repoWideReviewComments(ctx context.Context, prs map[string]string) error {
	reviews, err := r.itemMap(ctx, "review")
	if err != nil {
		return err
	}
	err = r.Source.ReviewComments(ctx, r.Since, func(p []provider.ReviewComment) error {
		return r.store.Tx(ctx, func(q *store.Q) error {
			for _, c := range p {
				issueID := prs[strconv.Itoa(c.Number)]
				if issueID == "" {
					continue
				}
				head := ""
				if is, err := q.IssueByID(ctx, issueID); err == nil && is.Pull != nil {
					head = is.Pull.HeadSHA
				}
				rid := reviews[strconv.FormatInt(c.ReviewID, 10)]
				if rid == "" { // the review was pending/unknown: keep the text as a PR comment
					c.Path = ""
				}
				if err := r.importInline(ctx, q, issueID, rid, head, c); err != nil {
					return err
				}
			}
			return nil
		})
	})
	if errors.Is(err, provider.ErrUnsupported) {
		return nil
	}
	return err
}
