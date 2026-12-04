// Package explore serves the cross-Repository reads behind the dashboard, the global Milestone
// list and Explore (M10.3). Every row is filtered with access.Can, the same way Issue search is.
package explore

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const (
	batch   = 100
	maxScan = 2000
)

// Service answers Explore, Milestone and feed queries.
type Service struct {
	Store  *store.Store
	Access *access.Service
}

// New returns a Service.
func New(st *store.Store) *Service { return &Service{Store: st, Access: access.New(st)} }

func page(limit int) int {
	if limit <= 0 || limit > 100 {
		return 30
	}
	return limit
}

func offset(c string) int {
	n, _ := strconv.Atoi(c)
	if n < 0 {
		return 0
	}
	return n
}

// repoCache resolves Repositories once per request and remembers whether the actor can read them.
type repoCache struct {
	s     *Service
	ctx   context.Context
	actor *store.UserRow
	m     map[string]*domain.Repo
}

func (s *Service) cache(ctx context.Context, actor *store.UserRow) *repoCache {
	return &repoCache{s: s, ctx: ctx, actor: actor, m: map[string]*domain.Repo{}}
}

func (c *repoCache) visible(id string) *domain.Repo {
	if r, ok := c.m[id]; ok {
		return r
	}
	r, err := c.s.Store.Q().RepoByID(c.ctx, id)
	if err != nil || !c.s.Access.Can(c.ctx, c.actor, r, access.Read) {
		r = nil
	}
	c.m[id] = r
	return r
}

// ---- Milestones ----

// MilestoneRef is a Milestone with its Repository.
type MilestoneRef struct {
	domain.Milestone
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

// MilestonePage is one page of the global Milestone list.
type MilestonePage struct {
	Milestones []MilestoneRef `json:"milestones"`
	Open       int            `json:"open_count"`
	Closed     int            `json:"closed_count"`
	Next       string         `json:"next_cursor"`
}

// Milestones lists Milestones across every Repository the actor may read.
func (s *Service) Milestones(ctx context.Context, actor *store.UserRow, query, state, sort, cursor string, limit int) (*MilestonePage, error) {
	limit, skip := page(limit), offset(cursor)
	rows, err := s.Store.Q().ListMilestonesAcross(ctx, store.MilestoneFilter{Query: query, Sort: sort, Limit: maxScan})
	if err != nil {
		return nil, err
	}
	c := s.cache(ctx, actor)
	p := &MilestonePage{Milestones: []MilestoneRef{}}
	seen := 0
	for _, m := range rows {
		r := c.visible(m.RepoID)
		if r == nil {
			continue
		}
		if m.State == "open" {
			p.Open++
		} else {
			p.Closed++
		}
		if state != "" && m.State != state {
			continue
		}
		seen++
		if seen <= skip {
			continue
		}
		if len(p.Milestones) == limit {
			p.Next = strconv.Itoa(skip + limit)
			continue
		}
		p.Milestones = append(p.Milestones, MilestoneRef{Milestone: m.Milestone, Owner: r.Owner, Repo: r.Name})
	}
	return p, nil
}

// ---- Explore ----

// RepoPage is one page of Explore Repositories.
type RepoPage struct {
	Repos []*domain.Repo `json:"repos"`
	Next  string         `json:"next_cursor"`
}

// Repos lists Repositories the actor may read.
func (s *Service) Repos(ctx context.Context, actor *store.UserRow, query, sort, cursor string, limit int) (*RepoPage, error) {
	limit, skip := page(limit), offset(cursor)
	p := &RepoPage{Repos: []*domain.Repo{}}
	seen := 0
	for off := 0; off < maxScan; off += batch {
		list, err := s.Store.Q().ExploreRepos(ctx, query, sort, batch, off)
		if err != nil {
			return nil, err
		}
		for _, r := range list {
			if !s.Access.Can(ctx, actor, r, access.Read) {
				continue
			}
			seen++
			if seen <= skip {
				continue
			}
			if len(p.Repos) == limit {
				p.Next = strconv.Itoa(skip + limit)
				return p, nil
			}
			p.Repos = append(p.Repos, r)
		}
		if len(list) < batch {
			break
		}
	}
	return p, nil
}

// UserPage is one page of Explore users.
type UserPage struct {
	Users []store.UserSummary `json:"users"`
	Next  string              `json:"next_cursor"`
}

// Users lists enabled users.
func (s *Service) Users(ctx context.Context, query, sort, cursor string, limit int) (*UserPage, error) {
	limit, skip := page(limit), offset(cursor)
	list, err := s.Store.Q().ExploreUsers(ctx, query, sort, limit+1, skip)
	if err != nil {
		return nil, err
	}
	p := &UserPage{Users: list}
	if len(list) > limit {
		p.Users, p.Next = list[:limit], strconv.Itoa(skip+limit)
	}
	return p, nil
}

// OrgPage is one page of Explore Organizations.
type OrgPage struct {
	Orgs []store.OrgSummary `json:"orgs"`
	Next string             `json:"next_cursor"`
}

// Orgs lists Organizations.
func (s *Service) Orgs(ctx context.Context, query, sort, cursor string, limit int) (*OrgPage, error) {
	limit, skip := page(limit), offset(cursor)
	list, err := s.Store.Q().ExploreOrgs(ctx, query, sort, limit+1, skip)
	if err != nil {
		return nil, err
	}
	p := &OrgPage{Orgs: list}
	if len(list) > limit {
		p.Orgs, p.Next = list[:limit], strconv.Itoa(skip+limit)
	}
	return p, nil
}

// ---- Feed ----

// FeedItem is one dashboard activity entry.
type FeedItem struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Actor     string `json:"actor"`
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	Number    int    `json:"number,omitempty"`
	Title     string `json:"title,omitempty"`
	Ref       string `json:"ref,omitempty"`
	CreatedAt string `json:"created_at"`
}

// FeedPage is one page of the dashboard feed.
type FeedPage struct {
	Items []FeedItem `json:"items"`
	Next  string     `json:"next_cursor"`
}

// Feed returns recent activity for the signed-in user. context is "me" (your own activity plus
// activity in Repositories you own or whose Organizations you belong to) or an Organization slug.
func (s *Service) Feed(ctx context.Context, actor *store.UserRow, context_, cursor string, limit int) (*FeedPage, error) {
	limit, skip := page(limit), offset(cursor)
	q := s.Store.Q()
	var owners []string
	actorID := ""
	if context_ == "" || context_ == "me" {
		owners, actorID = []string{actor.ID}, actor.ID
		orgs, err := q.ListOrgsForUser(ctx, actor.ID)
		if err != nil {
			return nil, err
		}
		for _, o := range orgs {
			owners = append(owners, o.ID)
		}
	} else {
		o, err := q.OrgBySlug(ctx, context_)
		if err != nil {
			return nil, domain.Err(domain.ErrNotFound, "org.not_found", "organization not found")
		}
		owners = []string{o.ID}
	}
	c := s.cache(ctx, actor)
	p := &FeedPage{Items: []FeedItem{}}
	seen := 0
	for off := 0; off < maxScan; off += batch {
		evs, err := q.FeedEvents(ctx, owners, actorID, false, batch, off)
		if err != nil {
			return nil, err
		}
		for _, e := range evs {
			r := c.visible(e.RepoID)
			if r == nil {
				continue
			}
			seen++
			if seen <= skip {
				continue
			}
			if len(p.Items) == limit {
				p.Next = strconv.Itoa(skip + limit)
				return p, nil
			}
			it := FeedItem{ID: e.ID, Type: e.Type, Actor: e.Actor, Owner: r.Owner, Repo: r.Name, CreatedAt: e.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")}
			var pl struct {
				Number int    `json:"number"`
				Title  string `json:"title"`
				Ref    string `json:"ref"`
				Tag    string `json:"tag"`
			}
			_ = json.Unmarshal([]byte(e.Payload), &pl)
			it.Number, it.Title, it.Ref = pl.Number, pl.Title, pl.Ref
			if e.Type == "release.published" {
				it.Ref = pl.Tag
			}
			if it.Number > 0 && it.Title == "" {
				if i, err := q.IssueByNumber(ctx, r.ID, it.Number); err == nil {
					it.Title = i.Title
				}
			}
			p.Items = append(p.Items, it)
		}
		if len(evs) < batch {
			break
		}
	}
	return p, nil
}
