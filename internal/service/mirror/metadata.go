package mirror

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/migrate/engine"
	"github.com/0funct0ry/clawhammer/internal/migrate/provider"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// metadataOverlap is how far before a sync's start the next incremental read begins, so an item
// edited while the sync ran is not missed.
const metadataOverlap = time.Minute

type cursor struct {
	Since time.Time `json:"since"`
}

// metadataKinds are the kinds a Mirror's metadata sync keeps current.
var metadataKinds = map[string]bool{
	engine.ItemLabels: true, engine.ItemMilestones: true, engine.ItemIssues: true,
	engine.ItemPulls: true, engine.ItemComments: true, engine.ItemReviews: true,
}

func (s *Service) provider(c provider.Config) (provider.Provider, error) {
	if s.NewProvider != nil {
		return s.NewProvider(c)
	}
	return provider.New(c)
}

// syncMetadata refreshes Issues, Pull Requests, comments, reviews, labels and Milestones of a pull
// Mirror from the source's API, reading only what changed since the last successful pass. The
// imported rows are the same read-only rows a migration creates (silent: no Events or Runs).
func (s *Service) syncMetadata(ctx context.Context, m *store.MirrorRow, r *domain.Repo, token string) (int, error) {
	start := s.Now()
	var cur cursor
	if m.MetadataCursor != "" {
		_ = json.Unmarshal([]byte(m.MetadataCursor), &cur)
	}
	web := strings.TrimSuffix(strings.TrimRight(m.RemoteURL, "/"), ".git")
	src, err := s.provider(provider.Config{Kind: m.Provider, WebURL: web, Token: token, HTTP: s.guard().Client(30*time.Second, 3)})
	if err != nil {
		return 0, err
	}
	warned := 0
	run := engine.New(s.Store, engine.Run{MirrorID: m.ID, RepoID: r.ID, Source: src, Items: metadataKinds, Update: true, Since: cur.Since, Now: s.Now,
		Warn: func(string) { warned++ }})
	if err := run.Execute(ctx); err != nil {
		return warned, err
	}
	b, _ := json.Marshal(cursor{Since: start.Add(-metadataOverlap)})
	return warned, s.Store.Tx(ctx, func(q *store.Q) error { return q.SetMirrorCursor(ctx, m.ID, string(b)) })
}
