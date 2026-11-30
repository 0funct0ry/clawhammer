// Package bus fans committed Events out to in-process subscribers (M16 D3).
// Writers never block: a subscriber whose buffer is full is dropped and must
// reconnect with Last-Event-ID. A poller over seq recovers Events committed by
// another process or missed after a crash.
package bus

import (
	"context"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

// Source reads the outbox.
type Source interface {
	EventsSinceSeq(ctx context.Context, after int64, limit int) ([]store.Event, error)
	MaxEventSeq(ctx context.Context) (int64, error)
}

// Sub is one subscription. C closes when the subscriber is dropped; Dropped then reports true.
type Sub struct {
	C       chan store.Event
	b       *Bus
	mu      sync.Mutex
	dropped bool
}

// Dropped reports whether the bus dropped this subscriber as too slow.
func (s *Sub) Dropped() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.dropped }

// Close unsubscribes.
func (s *Sub) Close() { s.b.remove(s, false) }

// Bus is the in-process Event bus.
type Bus struct {
	src      Source
	buf      int
	mu       sync.Mutex
	subs     map[*Sub]struct{}
	last     int64
	kick     chan struct{}
	pollEach time.Duration
}

// New creates a bus reading from src; buf is the per-subscriber channel size.
func New(src Source, buf int) *Bus {
	if buf <= 0 {
		buf = 64
	}
	return &Bus{src: src, buf: buf, subs: map[*Sub]struct{}{}, kick: make(chan struct{}, 1), pollEach: time.Second}
}

// SetPollInterval overrides the 1 s poller (tests).
func (b *Bus) SetPollInterval(d time.Duration) { b.pollEach = d }

// Kick asks the poller to look now (called after commits); never blocks.
func (b *Bus) Kick() {
	select {
	case b.kick <- struct{}{}:
	default:
	}
}

// Last returns the highest seq fanned out so far.
func (b *Bus) Last() int64 { b.mu.Lock(); defer b.mu.Unlock(); return b.last }

// Subscribe registers a subscriber. Events with seq <= Last() at call time are not delivered:
// replay them from the store first, then read C; the caller dedupes by seq.
func (b *Bus) Subscribe() *Sub {
	s := &Sub{C: make(chan store.Event, b.buf), b: b}
	b.mu.Lock()
	b.subs[s] = struct{}{}
	b.mu.Unlock()
	return s
}

func (b *Bus) remove(s *Sub, drop bool) {
	b.mu.Lock()
	_, ok := b.subs[s]
	delete(b.subs, s)
	b.mu.Unlock()
	if !ok {
		return
	}
	s.mu.Lock()
	s.dropped = drop
	s.mu.Unlock()
	close(s.C)
}

func (b *Bus) publish(e store.Event) {
	b.mu.Lock()
	if e.Seq <= b.last { // at most once per process
		b.mu.Unlock()
		return
	}
	b.last = e.Seq
	var slow []*Sub
	for s := range b.subs {
		select {
		case s.C <- e:
		default:
			slow = append(slow, s)
		}
	}
	b.mu.Unlock()
	for _, s := range slow {
		b.remove(s, true)
	}
}

// Poll fans out everything after the last seen seq once and returns how many Events went out.
func (b *Bus) Poll(ctx context.Context) (int, error) {
	n := 0
	for {
		evs, err := b.src.EventsSinceSeq(ctx, b.Last(), 200)
		if err != nil {
			return n, err
		}
		for _, e := range evs {
			b.publish(e)
			n++
		}
		if len(evs) < 200 {
			return n, nil
		}
	}
}

// Run starts at the current end of the outbox (history is replayed from the store, not the bus)
// and polls until ctx ends.
func (b *Bus) Run(ctx context.Context) error {
	max, err := b.src.MaxEventSeq(ctx)
	if err != nil {
		return err
	}
	b.mu.Lock()
	if b.last < max {
		b.last = max
	}
	b.mu.Unlock()
	t := time.NewTicker(b.pollEach)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		case <-b.kick:
		}
		_, _ = b.Poll(ctx)
	}
}
