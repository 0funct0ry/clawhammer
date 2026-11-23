package repo

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Social is the header data of a Repository: topics, website and the viewer's star/watch state.
type Social struct {
	Topics   []string `json:"topics"`
	Website  string   `json:"website"`
	Stars    int      `json:"stars"`
	Watchers int      `json:"watchers"`
	Forks    int      `json:"forks"`
	Starred  bool     `json:"starred"`
	Watching string   `json:"watching"`
}

// SocialOf loads the header data for r as seen by actor (nil for anonymous).
func (s *Service) SocialOf(ctx context.Context, actor *store.UserRow, r *domain.Repo) (*Social, error) {
	q := s.Store.Q()
	uid := ""
	if actor != nil {
		uid = actor.ID
	}
	out := &Social{}
	var err error
	if out.Topics, err = q.Topics(ctx, r.ID); err != nil {
		return nil, err
	}
	if out.Website, err = q.Website(ctx, r.ID); err != nil {
		return nil, err
	}
	if out.Stars, out.Starred, err = q.StarState(ctx, uid, r.ID); err != nil {
		return nil, err
	}
	if out.Watchers, out.Watching, err = q.WatchState(ctx, uid, r.ID); err != nil {
		return nil, err
	}
	return out, nil
}

// Stats are the summary-bar numbers of the Code view.
type Stats struct {
	Commits  int `json:"commits"`
	Branches int `json:"branches"`
	Tags     int `json:"tags"`
}

// StatsOf counts commits (from the commit index), branches and tags of r.
func (s *Service) StatsOf(ctx context.Context, r *domain.Repo) (*Stats, error) {
	out := &Stats{}
	if r.Empty {
		return out, nil
	}
	n, err := s.Store.Q().CountCommits(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	out.Commits = n
	bs, ts, err := s.Engine.Reader(r.OwnerID, r.ID).Refs()
	if err != nil {
		return nil, err
	}
	out.Branches, out.Tags = len(bs), len(ts)
	return out, nil
}

// SetStar stars or unstars r for actor. Requires read access (checked by Get).
func (s *Service) SetStar(ctx context.Context, actor *store.UserRow, r *domain.Repo, on bool) error {
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.SetStar(ctx, actor.ID, r.ID, on, s.Now()) })
}

// SetWatch sets actor's subscription mode on r; "" unsubscribes.
func (s *Service) SetWatch(ctx context.Context, actor *store.UserRow, r *domain.Repo, mode string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.SetWatch(ctx, actor.ID, r.ID, mode, s.Now()) })
}

// Starred lists the Repositories actor starred that they can still read.
func (s *Service) Starred(ctx context.Context, actor *store.UserRow) ([]*domain.Repo, error) {
	q := s.Store.Q()
	ids, err := q.StarredRepoIDs(ctx, actor.ID, 200)
	if err != nil {
		return nil, err
	}
	out := []*domain.Repo{}
	for _, id := range ids {
		r, err := q.RepoByID(ctx, id)
		if err == nil && s.Can(ctx, actor, r, Read) {
			out = append(out, r)
		}
	}
	return out, nil
}

// UpdateDetails changes the website and topics ("Edit repository details"); nil leaves a field alone.
func (s *Service) UpdateDetails(ctx context.Context, actor *store.UserRow, r *domain.Repo, website *string, topics *[]string) error {
	if !s.Can(ctx, actor, r, Admin) {
		return domain.Err(domain.ErrDenied, "repo.admin_required", "you need admin rights on this Repository")
	}
	var norm []string
	if topics != nil {
		var err error
		if norm, err = store.NormalizeTopics(*topics); err != nil {
			return err
		}
	}
	w := ""
	if website != nil {
		w = strings.TrimSpace(*website)
		if w != "" {
			u, err := url.Parse(w)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return domain.Err(domain.ErrInvalid, "repo.website", "website must be an http(s) URL")
			}
		}
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if website != nil {
			if err := q.SetWebsite(ctx, r.ID, w, s.Now()); err != nil {
				return err
			}
		}
		if topics != nil {
			return q.SetTopics(ctx, r.ID, norm)
		}
		return nil
	})
}

// ValidBranch reports whether b is an acceptable branch name.
func ValidBranch(b string) bool { return validBranch(b) }

// Languages returns language stats of the default branch, cached per default-branch commit.
func (s *Service) Languages(ctx context.Context, r *domain.Repo) ([]gitengine.LangStat, error) {
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	sha, _, err := rd.ResolveRev(r.DefaultBranch)
	if err != nil || sha == "" {
		return []gitengine.LangStat{}, nil
	}
	if cached, stats, err := s.Store.Q().Languages(ctx, r.ID); err == nil && cached == sha && stats != "" {
		var out []gitengine.LangStat
		if json.Unmarshal([]byte(stats), &out) == nil {
			return out, nil
		}
	}
	out, err := rd.Languages(sha)
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []gitengine.LangStat{}
	}
	if b, err := json.Marshal(out); err == nil {
		_ = s.Store.Tx(ctx, func(q *store.Q) error { return q.PutLanguages(ctx, r.ID, sha, string(b)) })
	}
	return out, nil
}
