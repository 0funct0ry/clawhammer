package store

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

func TestOrgLabels(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		now := time.Now().UTC().Truncate(time.Second)
		u := domain.NewID()
		if err := s.Q().CreateUser(ctx, u, "ann", "", "a@x.io", "h", false, now); err != nil {
			t.Fatal(err)
		}
		o := &domain.Org{ID: domain.NewID(), Slug: "acme"}
		if err := s.Tx(ctx, func(q *Q) error { return q.CreateOrg(ctx, o, u, now) }); err != nil {
			t.Fatal(err)
		}
		l := &domain.Label{ID: domain.NewID(), Name: "bug", Color: "d73a4a"}
		if err := s.Q().CreateOrgLabel(ctx, o.ID, l); err != nil {
			t.Fatal(err)
		}
		if err := s.Q().CreateOrgLabel(ctx, o.ID, &domain.Label{ID: domain.NewID(), Name: "bug", Color: "000000"}); !isKind(err, domain.ErrConflict) {
			t.Fatalf("duplicate: %v", err)
		}
		got, err := s.Q().OrgLabelByName(ctx, o.ID, "Bug")
		if err != nil || got.ID != l.ID {
			t.Fatal(got, err)
		}
		l.Color = "ffffff"
		if err := s.Q().UpdateOrgLabel(ctx, o.ID, l); err != nil {
			t.Fatal(err)
		}
		if err := s.Q().DeleteOrgLabel(ctx, o.ID, l.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Q().OrgLabelByName(ctx, o.ID, "bug"); !isKind(err, domain.ErrNotFound) {
			t.Fatal(err)
		}
	})
}
