package logs

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

func collect(in string) []string {
	var out []string
	s := &Splitter{Emit: func(t string) { out = append(out, t) }}
	_, _ = s.Write([]byte(in))
	s.Flush()
	return out
}

func TestSplitter(t *testing.T) {
	if got := collect("a\nb\r\nc"); strings.Join(got, "|") != "a|b|c" {
		t.Fatal(got)
	}
	if got := collect("10%\r50%\r100%\ndone\n"); strings.Join(got, "|") != "100%|done" {
		t.Fatal(got)
	}
	got := collect(strings.Repeat("x", MaxLine*2+10) + "\n")
	if len(got) != 3 || len(got[0]) != MaxLine || len(got[2]) != 10 {
		t.Fatalf("long line split into %d", len(got))
	}
	if got := collect("\x1b[31mred\x1b[0m\n"); got[0] != "\x1b[31mred\x1b[0m" {
		t.Fatal("ANSI must pass untouched")
	}
	// writes split mid-line
	var out []string
	s := &Splitter{Emit: func(t string) { out = append(out, t) }}
	_, _ = s.Write([]byte("he"))
	_, _ = s.Write([]byte("llo\nwor"))
	_, _ = s.Write([]byte("ld\n"))
	if strings.Join(out, "|") != "hello|world" {
		t.Fatal(out)
	}
}

type rig struct {
	h   *Hub
	st  *store.Store
	job string
	now time.Time
}

func newRig(t *testing.T) *rig {
	ctx := context.Background()
	st, err := store.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(ctx); err != nil {
		t.Fatal(err)
	}
	q := st.Q()
	now := time.Now()
	uid := domain.NewID()
	_ = q.CreateUser(ctx, uid, "d", "D", "d@x.io", "h", true, now)
	r := &domain.Repo{ID: domain.NewID(), OwnerKind: "user", OwnerID: uid, Name: "demo", Visibility: "public", DefaultBranch: "main"}
	_ = q.CreateRepo(ctx, r, now)
	run := &store.Run{RepoID: r.ID, PipelineStem: "ci", Trigger: "push", SHA: "a", Status: store.RunQueued, CreatedAt: now}
	j := &store.Job{Key: "a", Status: store.JobRunning}
	if err := q.InsertRun(ctx, run, []*store.Job{j}, nil); err != nil {
		t.Fatal(err)
	}
	h := NewHub(st, blob.NewLocal(t.TempDir()))
	rg := &rig{h: h, st: st, job: j.ID, now: now}
	h.Now = func() time.Time { return rg.now }
	return rg
}

func (r *rig) write(n int, from int) {
	for i := 0; i < n; i++ {
		r.h.Append(r.job, 1, 0, "stdout", fmt.Sprintf("line %d", from+i))
	}
}

type upper struct{}

func (upper) Mask(_, t string) string { return strings.ReplaceAll(t, "s3cret", "***") }

func TestMaskerAppliedBeforeStorageAndSSE(t *testing.T) {
	r := newRig(t)
	r.h.Masker = upper{}
	ch, cancel := r.h.Subscribe(r.job, 1)
	defer cancel()
	r.h.Append(r.job, 1, 0, "stdout", "token s3cret here")
	if e := <-ch; e.Line.Text != "token *** here" {
		t.Fatalf("sse leaked: %q", e.Line.Text)
	}
	r.h.End(r.job, 1, "completed", "success")
	ls, _ := r.h.Read(context.Background(), r.job, 1, 0, 10)
	if len(ls) != 1 || ls[0].Text != "token *** here" {
		t.Fatalf("stored leaked: %+v", ls)
	}
}

func TestReadAtEveryOffsetAcrossRingAndSegments(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	const total = RingLines + 1200
	r.write(2000, 1)
	r.rigAdvanceFlush()
	r.write(total-2000, 2001)
	// while live: ring covers the last 5000; earlier offsets come from segments+pending
	for _, after := range []int{0, 1, 999, 1200, 1999, 2000, 2001, 3000, total - 1, total} {
		ls, err := r.h.Read(ctx, r.job, 1, after, 5000)
		if err != nil {
			t.Fatal(err)
		}
		want := total - after
		if want > 5000 {
			want = 5000
		}
		if len(ls) != want {
			t.Fatalf("after=%d got %d want %d", after, len(ls), want)
		}
		for i, l := range ls {
			if l.N != after+1+i {
				t.Fatalf("after=%d gap at %d: got n=%d", after, i, l.N)
			}
		}
	}
	r.h.End(r.job, 1, "completed", "success")
	ls, _ := r.h.Read(ctx, r.job, 1, 4000, 5000)
	if len(ls) != total-4000 || ls[0].N != 4001 {
		t.Fatalf("after completion: %d lines from %d", len(ls), ls[0].N)
	}
	j, _ := r.st.Q().JobByID(ctx, r.job)
	if j.LogLines != total {
		t.Fatalf("log_lines %d", j.LogLines)
	}
}

func (r *rig) rigAdvanceFlush() {
	r.now = r.now.Add(SegmentMaxAge + time.Second)
	r.h.FlushDue()
}

func TestFlushBySizeAndTime(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	big := strings.Repeat("x", 1000)
	for i := 0; i < 300; i++ {
		r.h.Append(r.job, 1, 0, "stdout", big)
	}
	segs, _ := r.st.Q().LogSegments(ctx, r.job, 1, 0)
	if len(segs) != 1 {
		t.Fatalf("size flush: %d segments", len(segs))
	}
	r.h.Append(r.job, 1, 0, "stdout", "tail")
	if segs, _ = r.st.Q().LogSegments(ctx, r.job, 1, 0); len(segs) != 1 {
		t.Fatal("no time flush yet")
	}
	r.rigAdvanceFlush()
	if segs, _ = r.st.Q().LogSegments(ctx, r.job, 1, 0); len(segs) != 2 {
		t.Fatalf("time flush: %d segments", len(segs))
	}
}

func TestTruncationAndRetention(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.h.MaxBytes = 100
	for i := 0; i < 30; i++ {
		r.h.Append(r.job, 1, 0, "stdout", "0123456789")
	}
	r.h.End(r.job, 1, "completed", "success")
	ls, _ := r.h.Read(ctx, r.job, 1, 0, 100)
	if last := ls[len(ls)-1].Text; !strings.HasPrefix(last, "[log truncated") || len(ls) != 11 {
		t.Fatalf("%d lines, last %q", len(ls), last)
	}
	j, _ := r.st.Q().JobByID(ctx, r.job)
	if !j.LogTruncated {
		t.Fatal("job not marked truncated")
	}
	// retention
	now := time.Now()
	j.Status, j.Conclusion, j.CompletedAt = store.JobCompleted, store.ConclSuccess, &now
	_ = r.st.Q().UpdateJob(ctx, j)
	if n, _ := r.h.Sweep(ctx, now.Add(-time.Hour)); n != 0 {
		t.Fatal("too early to sweep")
	}
	if n, _ := r.h.Sweep(ctx, now.Add(time.Hour)); n == 0 {
		t.Fatal("sweep should delete")
	}
	if ls, _ := r.h.Read(ctx, r.job, 1, 0, 100); len(ls) != 0 {
		t.Fatal("logs should be gone")
	}
}

func TestAttemptsKeepSeparateNumbering(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	ch, cancel := r.h.Subscribe(r.job, 1)
	defer cancel()
	r.h.Append(r.job, 1, 0, "stdout", "a1")
	r.h.Append(r.job, 1, 0, "stdout", "a2")
	if n := r.h.Append(r.job, 2, 0, "stdout", "b1"); n != 1 {
		t.Fatalf("attempt 2 must restart at 1, got %d", n)
	}
	var kinds []string
	for len(ch) > 0 {
		kinds = append(kinds, (<-ch).Kind)
	}
	if strings.Join(kinds, ",") != "line,line,attempt,line" {
		t.Fatal(kinds)
	}
	r.h.End(r.job, 2, "completed", "success")
	if ls, _ := r.h.Read(ctx, r.job, 1, 0, 10); len(ls) != 2 {
		t.Fatal("attempt 1 logs must be kept")
	}
	if ls, _ := r.h.Read(ctx, r.job, 2, 0, 10); len(ls) != 1 {
		t.Fatal("attempt 2 logs")
	}
}

func TestMemoryBoundedFor200kLines(t *testing.T) {
	r := newRig(t)
	line := strings.Repeat("y", 100)
	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	for i := 0; i < 200000; i++ {
		r.h.Append(r.job, 1, 0, "stdout", line)
	}
	runtime.GC()
	runtime.ReadMemStats(&m1)
	if grown := int64(m1.HeapAlloc) - int64(m0.HeapAlloc); grown > 32<<20 {
		t.Fatalf("heap grew %d MiB for 200k lines", grown>>20)
	}
}
