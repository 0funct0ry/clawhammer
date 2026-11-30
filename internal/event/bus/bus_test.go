package bus

import (
	"context"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

type fake struct{ evs []store.Event }

func (f *fake) EventsSinceSeq(_ context.Context, after int64, limit int) ([]store.Event, error) {
	var out []store.Event
	for _, e := range f.evs {
		if e.Seq > after && len(out) < limit {
			out = append(out, e)
		}
	}
	return out, nil
}
func (f *fake) MaxEventSeq(context.Context) (int64, error) {
	if len(f.evs) == 0 {
		return 0, nil
	}
	return f.evs[len(f.evs)-1].Seq, nil
}

func TestOrderingAndAtMostOnce(t *testing.T) {
	f := &fake{}
	b := New(f, 16)
	s := b.Subscribe()
	for i := 1; i <= 5; i++ {
		f.evs = append(f.evs, store.Event{Seq: int64(i), ID: "e"})
	}
	if _, err := b.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Poll(context.Background()); err != nil { // second poll: nothing new
		t.Fatal(err)
	}
	for i := 1; i <= 5; i++ {
		if e := <-s.C; e.Seq != int64(i) {
			t.Fatalf("got %d want %d", e.Seq, i)
		}
	}
	select {
	case e := <-s.C:
		t.Fatalf("duplicate %v", e)
	default:
	}
}

func TestSlowSubscriberDropped(t *testing.T) {
	f := &fake{}
	b := New(f, 2)
	s := b.Subscribe()
	for i := 1; i <= 5; i++ {
		f.evs = append(f.evs, store.Event{Seq: int64(i)})
	}
	if _, err := b.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	n := 0
	for range s.C {
		n++
	}
	if !s.Dropped() || n != 2 {
		t.Fatalf("dropped=%v n=%d", s.Dropped(), n)
	}
}

func TestRunRecoversMissedEvents(t *testing.T) {
	f := &fake{evs: []store.Event{{Seq: 1}}}
	b := New(f, 8)
	b.SetPollInterval(10 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = b.Run(ctx) }()
	time.Sleep(30 * time.Millisecond)
	s := b.Subscribe()
	f.evs = append(f.evs, store.Event{Seq: 2}) // committed by "another process"
	select {
	case e := <-s.C:
		if e.Seq != 2 {
			t.Fatal(e.Seq)
		}
	case <-time.After(time.Second):
		t.Fatal("poller did not recover event")
	}
}
