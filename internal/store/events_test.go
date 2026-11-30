package store

import (
	"context"
	"testing"
	"time"
)

func TestEventSeqAndSweep(t *testing.T) {
	forEachDialect(t, func(t *testing.T, s *Store) {
		ctx := context.Background()
		if _, err := s.Up(ctx); err != nil {
			t.Fatal(err)
		}
		hooks := 0
		s.SetEventHook(func() { hooks++ })
		old := time.Now().Add(-10 * 24 * time.Hour)
		if err := s.Tx(ctx, func(q *Q) error {
			if err := q.InsertEvent(ctx, "push", "", "", "", map[string]string{}, old); err != nil {
				return err
			}
			return q.InsertEvent(ctx, "repo.created", "", "", "", map[string]string{}, time.Now())
		}); err != nil {
			t.Fatal(err)
		}
		if hooks != 1 {
			t.Fatalf("hook fired %d times", hooks)
		}
		evs, err := s.Q().EventsSinceSeq(ctx, 0, 10)
		if err != nil || len(evs) != 2 || evs[0].Seq != 1 || evs[1].Seq != 2 || evs[0].Visibility != "public" {
			t.Fatal(evs, err)
		}
		n, err := s.Q().SweepEvents(ctx, time.Now().Add(-7*24*time.Hour))
		if err != nil || n != 1 {
			t.Fatal(n, err)
		}
		if o, _ := s.Q().OldestEventSeq(ctx); o != 2 {
			t.Fatal(o)
		}
	})
}
