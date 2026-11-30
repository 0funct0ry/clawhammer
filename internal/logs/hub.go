package logs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/klauspost/compress/zstd"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Tunables from M13 §8.
const (
	RingLines     = 5000
	SegmentBytes  = 256 << 10
	SegmentMaxAge = 5 * time.Second
	DefaultMax    = 64 << 20
)

// Line is one stored log line.
type Line struct {
	N      int       `json:"n"`
	Step   int       `json:"step"`
	TS     time.Time `json:"ts"`
	Stream string    `json:"stream"`
	Text   string    `json:"text"`
}

// Event is what live subscribers receive.
type Event struct {
	Kind string // line|step|attempt|end
	Line Line
	Data any // payload for step, attempt and end
}

type sub struct {
	ch   chan Event
	once sync.Once
}

func (s *sub) close() { s.once.Do(func() { close(s.ch) }) }

// Masker hides secret values before storage and SSE (a no-op unless a secret masker is plugged in).
type Masker interface {
	Mask(jobID, text string) string
}

type nopMasker struct{}

func (nopMasker) Mask(_, t string) string { return t }

// Hub captures, stores and serves Job logs.
type Hub struct {
	Store    *store.Store
	Blobs    blob.Store
	Masker   Masker
	MaxBytes int64
	Now      func() time.Time

	mu     sync.Mutex
	states map[string]*state
}

type state struct {
	mu        sync.Mutex
	attempt   int
	next      int
	ring      []Line
	pending   []Line
	pendBytes int
	seq       int
	bytes     int64
	truncated bool
	lastFlush time.Time
	subs      map[*sub]struct{}
}

// NewHub returns a Hub.
func NewHub(st *store.Store, b blob.Store) *Hub {
	return &Hub{Store: st, Blobs: b, Masker: nopMasker{}, MaxBytes: DefaultMax, Now: time.Now, states: map[string]*state{}}
}

func (h *Hub) get(jobID string, attempt int) *state {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.states[jobID]
	var inherited map[*sub]struct{}
	if s != nil && s.attempt != attempt {
		_ = h.flushLocked(jobID, s)
		s.mu.Lock()
		inherited = s.subs
		s.mu.Unlock()
		s = nil
	}
	if s == nil {
		s = &state{attempt: attempt, next: 1, lastFlush: h.Now(), subs: map[*sub]struct{}{}}
		if inherited != nil {
			s.subs = inherited
			s.broadcast(Event{Kind: "attempt", Data: map[string]int{"attempt": attempt}})
		}
		// resume numbering when this attempt already has stored segments (server restart)
		if segs, err := h.Store.Q().LogSegments(context.Background(), jobID, attempt, 0); err == nil && len(segs) > 0 {
			last := segs[len(segs)-1]
			s.next, s.seq = last.LastLine+1, last.Seq+1
		}
		h.states[jobID] = s
	}
	return s
}

func (s *state) broadcast(e Event) {
	for sb := range s.subs {
		select {
		case sb.ch <- e:
		default: // slow client: drop it; it reconnects with Last-Event-ID
			delete(s.subs, sb)
			sb.close()
		}
	}
}

// Append stores one line (already split) for a Job attempt and returns its number (0 when dropped).
func (h *Hub) Append(jobID string, attempt, step int, stream, text string) int {
	s := h.get(jobID, attempt)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.truncated {
		return 0
	}
	text = h.Masker.Mask(jobID, text)
	max := h.MaxBytes
	if max <= 0 {
		max = DefaultMax
	}
	if s.bytes+int64(len(text)) > max {
		s.truncated = true
		text, stream = fmt.Sprintf("[log truncated at %d MiB]", max>>20), "stderr"
	}
	s.bytes += int64(len(text))
	l := Line{N: s.next, Step: step, TS: h.Now().UTC(), Stream: stream, Text: text}
	s.next++
	s.ring = append(s.ring, l)
	if len(s.ring) >= 2*RingLines {
		s.ring = append([]Line(nil), s.ring[len(s.ring)-RingLines:]...)
	}
	s.pending = append(s.pending, l)
	s.pendBytes += len(text) + 48
	s.broadcast(Event{Kind: "line", Line: l})
	if s.pendBytes >= SegmentBytes {
		_ = h.flushState(jobID, s)
	}
	return l.N
}

// PublishStep tells live subscribers about a Step state change.
func (h *Hub) PublishStep(jobID string, attempt int, data any) {
	s := h.get(jobID, attempt)
	s.mu.Lock()
	s.broadcast(Event{Kind: "step", Data: data})
	s.mu.Unlock()
}

// FlushDue writes segments whose oldest pending line is older than SegmentMaxAge.
func (h *Hub) FlushDue() {
	h.mu.Lock()
	type kv struct {
		id string
		s  *state
	}
	var all []kv
	for id, s := range h.states {
		if s != nil {
			all = append(all, kv{id, s})
		}
	}
	h.mu.Unlock()
	for _, x := range all {
		x.s.mu.Lock()
		if len(x.s.pending) > 0 && h.Now().Sub(x.s.lastFlush) >= SegmentMaxAge {
			_ = h.flushState(x.id, x.s)
		}
		x.s.mu.Unlock()
	}
}

// Run flushes due segments periodically until ctx ends.
func (h *Hub) Run(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.FlushDue()
		}
	}
}

func (h *Hub) flushLocked(jobID string, s *state) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return h.flushState(jobID, s)
}

// flushState writes pending lines as one segment; the caller holds s.mu.
func (h *Hub) flushState(jobID string, s *state) error {
	s.lastFlush = h.Now()
	if len(s.pending) == 0 {
		return nil
	}
	var raw bytes.Buffer
	enc := json.NewEncoder(&raw)
	for _, l := range s.pending {
		_ = enc.Encode(l)
	}
	zw, _ := zstd.NewWriter(nil)
	comp := zw.EncodeAll(raw.Bytes(), nil)
	key := fmt.Sprintf("logs/%s/%d/%06d.ndjson.zst", jobID, s.attempt, s.seq)
	ctx := context.Background()
	if err := h.Blobs.Put(ctx, key, comp); err != nil {
		return err
	}
	seg := store.LogSegment{JobID: jobID, Attempt: s.attempt, Seq: s.seq, BlobKey: key, FirstLine: s.pending[0].N,
		LastLine: s.pending[len(s.pending)-1].N, Bytes: raw.Len(), CompressedBytes: len(comp)}
	if err := h.Store.Q().InsertLogSegment(ctx, seg); err != nil {
		return err
	}
	_ = h.Store.Q().SetJobLogStats(ctx, jobID, int64(s.next-1), s.bytes, s.truncated)
	s.seq++
	s.pending, s.pendBytes = nil, 0
	return nil
}

// End performs the final flush, notifies subscribers and drops the in-memory state.
func (h *Hub) End(jobID string, attempt int, status, conclusion string) {
	h.mu.Lock()
	s := h.states[jobID]
	h.mu.Unlock()
	if s == nil {
		return
	}
	s.mu.Lock()
	_ = h.flushState(jobID, s)
	s.broadcast(Event{Kind: "end", Data: map[string]string{"status": status, "conclusion": conclusion}})
	for sb := range s.subs {
		sb.close()
	}
	s.subs = map[*sub]struct{}{}
	s.mu.Unlock()
	h.mu.Lock()
	if h.states[jobID] == s {
		delete(h.states, jobID)
	}
	h.mu.Unlock()
	if u, ok := h.Masker.(interface{ Unregister(string) }); ok {
		u.Unregister(jobID)
	}
}

// Subscribe registers for live events of a running Job attempt. The channel closes on end,
// when the client is too slow, or after cancel.
func (h *Hub) Subscribe(jobID string, attempt int) (<-chan Event, func()) {
	s := h.get(jobID, attempt)
	sb := &sub{ch: make(chan Event, 4096)}
	s.mu.Lock()
	s.subs[sb] = struct{}{}
	s.mu.Unlock()
	return sb.ch, func() {
		s.mu.Lock()
		delete(s.subs, sb)
		idle := len(s.subs) == 0 && s.next == 1 && len(s.pending) == 0
		s.mu.Unlock()
		sb.close()
		if idle { // never written to (a Subscribe that raced with the end of the Job)
			h.mu.Lock()
			if h.states[jobID] == s {
				delete(h.states, jobID)
			}
			h.mu.Unlock()
		}
	}
}

// Read returns up to limit lines with n > after for a Job attempt, from the ring when possible,
// otherwise from segments plus the unflushed tail.
func (h *Hub) Read(ctx context.Context, jobID string, attempt, after, limit int) ([]Line, error) {
	if limit <= 0 || limit > 5000 {
		limit = 1000
	}
	h.mu.Lock()
	s := h.states[jobID]
	h.mu.Unlock()
	var live []Line
	var inRing bool
	if s != nil {
		s.mu.Lock()
		if s.attempt == attempt {
			if len(s.ring) == 0 || after+1 >= s.ring[0].N {
				for _, l := range s.ring {
					if l.N > after && len(live) < limit {
						live = append(live, l)
					}
				}
				inRing = true
			} else {
				live = append(live, s.pending...)
			}
		}
		s.mu.Unlock()
	}
	if inRing {
		return live, nil
	}
	segs, err := h.Store.Q().LogSegments(ctx, jobID, attempt, after)
	if err != nil {
		return nil, err
	}
	var out []Line
	dec, _ := zstd.NewReader(nil)
	defer dec.Close()
	for _, sg := range segs {
		b, err := h.Blobs.Get(ctx, sg.BlobKey, 0, -1)
		if err != nil {
			return nil, err
		}
		raw, err := dec.DecodeAll(b, nil)
		if err != nil {
			return nil, err
		}
		for _, ln := range bytes.Split(raw, []byte("\n")) {
			if len(ln) == 0 {
				continue
			}
			var l Line
			if json.Unmarshal(ln, &l) == nil && l.N > after {
				out = append(out, l)
			}
		}
	}
	out = append(out, live...)
	sort.Slice(out, func(i, j int) bool { return out[i].N < out[j].N })
	// de-duplicate lines present in both a segment and the pending tail
	uniq := out[:0]
	for _, l := range out {
		if len(uniq) == 0 || uniq[len(uniq)-1].N != l.N {
			uniq = append(uniq, l)
		}
	}
	if len(uniq) > limit {
		uniq = uniq[:limit]
	}
	return uniq, nil
}

// Sweep deletes log segments of Jobs completed before cutoff (retention) and returns the count.
func (h *Hub) Sweep(ctx context.Context, cutoff time.Time) (int, error) {
	segs, err := h.Store.Q().ExpiredLogSegments(ctx, cutoff)
	if err != nil {
		return 0, err
	}
	for _, sg := range segs {
		_ = h.Blobs.Delete(ctx, sg.BlobKey)
	}
	return len(segs), h.Store.Q().DeleteLogSegments(ctx, segs)
}
