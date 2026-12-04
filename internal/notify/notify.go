// Package notify derives in-app notifications from Events: one consumer of the bus (M16 D9).
// One row per (principal, subject) is created or updated in place and re-marked unread.
package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/event/bus"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Reasons, strongest first (a principal gets the strongest reason that applies).
const (
	Mention           = "mention"
	ReviewRequested   = "review_requested"
	Assigned          = "assigned"
	Author            = "author"
	Participating     = "participating"
	Subscribed        = "subscribed"
	CheckFailed       = "check_failed"
	ApprovalRequested = "approval_requested"
	TransferRequested = "transfer_requested"
	WebhookDisabled   = "webhook_disabled"
	MirrorFailed      = "mirror_failed"
	Migration         = "migration"
)

// Reasons lists every reason for the settings matrix.
var Reasons = []string{Mention, ReviewRequested, Assigned, Author, Participating, Subscribed, CheckFailed, ApprovalRequested, TransferRequested, WebhookDisabled, MirrorFailed, Migration}

var rank = map[string]int{Mention: 0, ReviewRequested: 1, Assigned: 2, Author: 3, Participating: 4, Subscribed: 5}

// MaxTeamRecipients bounds @org/team expansion.
const MaxTeamRecipients = 100

// Service derives notifications.
type Service struct {
	Store  *store.Store
	Access *access.Service
	Bus    *bus.Bus
	Now    func() time.Time
	Log    *slog.Logger
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Start consumes the bus until ctx ends.
func (s *Service) Start(ctx context.Context) {
	sub := s.Bus.Subscribe()
	go func() {
		defer func() { sub.Close() }()
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-sub.C:
				if !ok {
					if sub.Dropped() {
						sub = s.Bus.Subscribe()
						continue
					}
					return
				}
				if err := s.Handle(ctx, e); err != nil && s.Log != nil {
					s.Log.Error("notification derivation failed", "event", e.ID, "err", err)
				}
			}
		}
	}()
}

type draft struct {
	kind, id, ref, title, url string
	who                       map[string]string // principal id -> reason
}

func (d *draft) add(pid, reason string) {
	if pid == "" {
		return
	}
	if cur, ok := d.who[pid]; ok && rank[cur] <= rank[reason] {
		return
	}
	d.who[pid] = reason
}

func direct(r string) bool { return r == Mention || r == ReviewRequested || r == Assigned }

// Handle derives the notifications of one Event.
func (s *Service) Handle(ctx context.Context, e store.Event) error {
	if e.RepoID == "" {
		return nil
	}
	q := s.Store.Q()
	r, err := q.RepoByID(ctx, e.RepoID)
	if err != nil {
		return nil
	}
	var p struct {
		Number    int    `json:"number"`
		CommentID string `json:"comment_id"`
		ReviewID  string `json:"review_id"`
		Reviewer  string `json:"reviewer"`
		Assignee  string `json:"assignee"`
		Run       string `json:"run"`
		To        string `json:"to"`
	}
	_ = json.Unmarshal([]byte(e.Payload), &p)
	repoRef := r.Owner + "/" + r.Name
	d := &draft{who: map[string]string{}}

	subject := func() (*domain.Issue, bool) {
		if p.Number == 0 {
			return nil, false
		}
		i, err := q.IssueByNumber(ctx, r.ID, p.Number)
		if err != nil {
			return nil, false
		}
		kind, seg := "issue", "issues"
		if i.Kind == "pr" {
			kind, seg = "pull", "pulls"
		}
		d.kind, d.id, d.title = kind, i.ID, i.Title
		d.ref = fmt.Sprintf("%s#%d", repoRef, i.Number)
		d.url = fmt.Sprintf("/%s/%s/%d", repoRef, seg, i.Number)
		return i, true
	}
	people := func(i *domain.Issue) {
		d.add(i.Author.ID, Author)
		for _, a := range i.Assignees {
			d.add(a.ID, Participating)
		}
		if ps, err := q.IssueParticipants(ctx, i.ID); err == nil {
			for _, x := range ps {
				d.add(x.ID, Participating)
			}
		}
	}
	explicit := func(i *domain.Issue) { // explicit subscribers and Repository watchers of level "all"
		ws, _ := q.RepoWatchers(ctx, r.ID, "all")
		for _, w := range ws {
			d.add(w, Subscribed)
		}
		_ = i
	}
	mentions := func(body string) {
		for _, m := range ParseMentions(body) {
			s.expandMention(ctx, q, m, d)
		}
	}

	switch e.Type {
	case "issue.opened", "pull.opened":
		i, ok := subject()
		if !ok {
			return nil
		}
		mentions(i.Body)
		explicit(i)
		for _, a := range i.Assignees {
			d.add(a.ID, Assigned)
		}
	case "issue.assigned":
		i, ok := subject()
		if !ok {
			return nil
		}
		if x, err := q.PrincipalBySlug(ctx, p.Assignee); err == nil {
			d.add(x.ID, Assigned)
		}
		people(i)
	case "pull.review_requested":
		i, ok := subject()
		if !ok {
			return nil
		}
		if x, err := q.PrincipalBySlug(ctx, p.Reviewer); err == nil {
			d.add(x.ID, ReviewRequested)
		}
		_ = i
	case "comment.created", "comment.edited":
		i, ok := subject()
		if !ok {
			return nil
		}
		c, err := q.CommentByID(ctx, p.CommentID)
		if err != nil {
			return nil
		}
		mentions(c.Body)
		if e.Type == "comment.created" {
			people(i)
			explicit(i)
		}
	case "review.submitted":
		i, ok := subject()
		if !ok {
			return nil
		}
		if v, err := q.ReviewByID(ctx, p.ReviewID); err == nil {
			mentions(v.Body)
		}
		people(i)
		explicit(i)
	case "issue.closed", "issue.reopened", "pull.merged", "pull.closed", "pull.reopened", "pull.ready":
		i, ok := subject()
		if !ok {
			return nil
		}
		people(i)
		explicit(i)
	case "run.completed":
		run, err := q.RunByID(ctx, p.Run)
		if err != nil || run.PRID == "" || (run.Conclusion != "failure" && run.Conclusion != "timed_out") {
			return nil
		}
		i, err := q.IssueByID(ctx, run.PRID)
		if err != nil {
			return nil
		}
		d.kind, d.id = "run", run.ID
		d.title = fmt.Sprintf("Run #%d (%s) %s on %s", run.Number, run.PipelineStem, run.Conclusion, i.Title)
		d.ref = fmt.Sprintf("%s#%d", repoRef, i.Number)
		d.url = fmt.Sprintf("/%s/runs/%d", repoRef, run.Number)
		d.who[i.Author.ID] = CheckFailed
	case "run.queued":
		run, err := q.RunByID(ctx, p.Run)
		if err != nil || run.Approval != store.ApprovalRequired {
			return nil
		}
		d.kind, d.id = "run", run.ID
		d.title = fmt.Sprintf("Run #%d (%s) needs approval", run.Number, run.PipelineStem)
		d.ref = repoRef
		d.url = fmt.Sprintf("/%s/runs/%d", repoRef, run.Number)
		for _, id := range s.writers(ctx, q, r) {
			d.who[id] = ApprovalRequested
		}
	case "repo.transfer_requested":
		x, err := q.PrincipalBySlug(ctx, p.To)
		if err != nil {
			return nil
		}
		d.kind, d.id, d.ref = "repo", r.ID, repoRef
		d.title = "Transfer of " + repoRef + " requested"
		d.url = "/" + repoRef
		d.who[x.ID] = TransferRequested
	default:
		return nil
	}
	return s.deliver(ctx, q, r, e, d)
}

func (s *Service) deliver(ctx context.Context, q *store.Q, r *domain.Repo, e store.Event, d *draft) error {
	if d.kind == "" {
		return nil
	}
	for pid, reason := range d.who {
		if pid == e.ActorID { // never notify the actor about their own action
			continue
		}
		if !s.allowed(ctx, q, r, d, pid, reason) {
			continue
		}
		n := &store.Notification{ID: domain.NewID(), PrincipalID: pid, RepoID: r.ID, SubjectKind: d.kind, SubjectID: d.id, SubjectRef: d.ref,
			Reason: reason, Title: d.title, URL: d.url, EventID: e.ID, ActorID: e.ActorID, CreatedAt: s.now()}
		if _, err := q.UpsertNotification(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

// allowed applies per-recipient rules: a User (never an Agent), enabled, able to read, not muted,
// reason switched on, and the Repository Watch level.
func (s *Service) allowed(ctx context.Context, q *store.Q, r *domain.Repo, d *draft, pid, reason string) bool {
	u, err := q.UserByID(ctx, pid)
	if err != nil || u.DisabledAt != nil {
		return false
	}
	if reason != TransferRequested && !s.Access.Can(ctx, u, r, access.Read) {
		return false
	}
	if prefs, err := q.NotificationPrefs(ctx, pid); err == nil {
		if on, set := prefs[reason]; set && !on {
			return false
		}
	}
	if d.kind == "issue" || d.kind == "pull" {
		if sub, explicit, err := q.IssueSubscriptionState(ctx, d.id, pid); err == nil && explicit && !sub {
			return false // explicit mute wins
		}
	}
	if lvl, _ := q.RepoWatchLevel(ctx, r.ID, pid); lvl == "ignore" && !direct(reason) && reason != CheckFailed && reason != ApprovalRequested && reason != TransferRequested {
		return false
	}
	return true
}

func (s *Service) expandMention(ctx context.Context, q *store.Q, m Mentioned, d *draft) {
	if m.Team == "" {
		if x, err := q.PrincipalBySlug(ctx, m.Slug); err == nil {
			d.add(x.ID, Mention)
		}
		return
	}
	o, err := q.OrgBySlug(ctx, m.Slug)
	if err != nil {
		return
	}
	t, err := q.TeamBySlug(ctx, o.ID, m.Team)
	if err != nil {
		return
	}
	ms, err := q.ListTeamMembers(ctx, t.ID)
	if err != nil {
		return
	}
	for i, x := range ms {
		if i >= MaxTeamRecipients {
			break
		}
		d.add(x.UserID, Mention)
	}
}

// writers returns the Users who may approve Runs on r: the owner (or Organization owners) and direct or Team grants with write or admin.
func (s *Service) writers(ctx context.Context, q *store.Q, r *domain.Repo) []string {
	set := map[string]bool{}
	if r.OwnerKind == domain.OwnerOrg {
		if ms, err := q.ListOrgMembers(ctx, r.OwnerID); err == nil {
			for _, m := range ms {
				if m.Role == domain.OrgOwner {
					set[m.UserID] = true
				}
			}
		}
	} else {
		set[r.OwnerID] = true
	}
	if gs, err := q.ListGrants(ctx, r.ID); err == nil {
		for _, g := range gs {
			if g.Role != domain.RoleWrite && g.Role != domain.RoleAdmin {
				continue
			}
			if g.SubjectKind == "principal" {
				set[g.SubjectID] = true
			} else if ms, err := q.ListTeamMembers(ctx, g.SubjectID); err == nil {
				for _, m := range ms {
					set[m.UserID] = true
				}
			}
		}
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	return out
}

// WebhookDisabled notifies the people who manage a Webhook that it was disabled after repeated failures.
func (s *Service) WebhookDisabled(ctx context.Context, h *store.Webhook) {
	q := s.Store.Q()
	var ids []string
	var url, name string
	repoID := ""
	if h.ScopeKind == "org" {
		o, err := q.OrgByID(ctx, h.ScopeID)
		if err != nil {
			return
		}
		ms, _ := q.ListOrgMembers(ctx, o.ID)
		for _, m := range ms {
			if m.Role == domain.OrgOwner {
				ids = append(ids, m.UserID)
			}
		}
		url, name = "/"+o.Slug+"/-/settings/webhooks", o.Slug
	} else {
		r, err := q.RepoByID(ctx, h.ScopeID)
		if err != nil {
			return
		}
		repoID = r.ID
		set := map[string]bool{}
		if r.OwnerKind == domain.OwnerOrg {
			ms, _ := q.ListOrgMembers(ctx, r.OwnerID)
			for _, m := range ms {
				if m.Role == domain.OrgOwner {
					set[m.UserID] = true
				}
			}
		} else {
			set[r.OwnerID] = true
		}
		if gs, err := q.ListGrants(ctx, r.ID); err == nil {
			for _, g := range gs {
				if g.SubjectKind == "principal" && g.Role == domain.RoleAdmin {
					set[g.SubjectID] = true
				}
			}
		}
		for id := range set {
			ids = append(ids, id)
		}
		url, name = "/"+r.Owner+"/"+r.Name+"/settings/webhooks", r.Owner+"/"+r.Name
	}
	title := "Webhook " + firstNonEmpty(h.Name, h.URL) + " was disabled: " + h.DisabledReason
	for _, id := range ids {
		if on, set := prefsOn(ctx, q, id, WebhookDisabled); set && !on {
			continue
		}
		_, _ = q.UpsertNotification(ctx, &store.Notification{ID: domain.NewID(), PrincipalID: id, RepoID: repoID, SubjectKind: "repo", SubjectID: "webhook:" + h.ID,
			SubjectRef: name, Reason: WebhookDisabled, Title: title, URL: url, EventID: "webhook-disabled:" + h.ID + ":" + s.now().Format(time.RFC3339), CreatedAt: s.now()})
	}
}

// MirrorFailed notifies the people who administer a Repository that a Mirror has failed
// repeatedly (its third consecutive failure).
func (s *Service) MirrorFailed(ctx context.Context, m *store.MirrorRow, r *domain.Repo) {
	q := s.Store.Q()
	set := map[string]bool{}
	if r.OwnerKind == domain.OwnerOrg {
		ms, _ := q.ListOrgMembers(ctx, r.OwnerID)
		for _, om := range ms {
			if om.Role == domain.OrgOwner {
				set[om.UserID] = true
			}
		}
	} else {
		set[r.OwnerID] = true
	}
	if gs, err := q.ListGrants(ctx, r.ID); err == nil {
		for _, g := range gs {
			if g.SubjectKind == "principal" && g.Role == domain.RoleAdmin {
				set[g.SubjectID] = true
			}
		}
	}
	title := "The " + m.Direction + " Mirror of " + r.Owner + "/" + r.Name + " failed " + strconv.Itoa(m.ConsecutiveFailures) + " times in a row: " + m.LastError
	for id := range set {
		if on, isSet := prefsOn(ctx, q, id, MirrorFailed); isSet && !on {
			continue
		}
		_, _ = q.UpsertNotification(ctx, &store.Notification{ID: domain.NewID(), PrincipalID: id, RepoID: r.ID, SubjectKind: "repo", SubjectID: "mirror:" + m.ID,
			SubjectRef: r.Owner + "/" + r.Name, Reason: MirrorFailed, Title: title, URL: "/" + r.Owner + "/" + r.Name + "/settings/mirrors",
			EventID: "mirror-failed:" + m.ID + ":" + s.now().Format(time.RFC3339), CreatedAt: s.now()})
	}
}

// MigrationFinished notifies the requester that a migration completed or failed.
func (s *Service) MigrationFinished(ctx context.Context, m *store.MigrationRow) {
	q := s.Store.Q()
	if on, set := prefsOn(ctx, q, m.RequestedBy, Migration); set && !on {
		return
	}
	r, err := q.RepoByID(ctx, m.RepoID)
	if err != nil {
		return
	}
	ref := r.Owner + "/" + r.Name
	title := "Migration of " + ref + " completed"
	if m.WarningCount > 0 {
		title += " with " + strconv.Itoa(m.WarningCount) + " warnings"
	}
	if m.Status == store.MigFailed {
		title = "Migration of " + ref + " failed: " + m.Error
	}
	_, _ = q.UpsertNotification(ctx, &store.Notification{ID: domain.NewID(), PrincipalID: m.RequestedBy, RepoID: r.ID, SubjectKind: "repo", SubjectID: "migration:" + m.ID,
		SubjectRef: ref, Reason: Migration, Title: title, URL: "/migrations/" + m.ID, EventID: "migration:" + m.ID + ":" + m.Status, CreatedAt: s.now()})
}

func prefsOn(ctx context.Context, q *store.Q, pid, reason string) (on, set bool) {
	p, err := q.NotificationPrefs(ctx, pid)
	if err != nil {
		return true, false
	}
	on, set = p[reason]
	return
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
