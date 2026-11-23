// Package diff is the in-tree line diff used by the code browser: a Myers
// shortest-edit-script, a hunk builder with context, whitespace-insensitive
// comparison and a similarity score for rename detection (SPEC §8.2). No
// diff library is imported.
package diff

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Kind classifies one line of a hunk.
type Kind byte

// Line kinds.
const (
	Context Kind = ' '
	Add     Kind = '+'
	Del     Kind = '-'
)

// MarshalJSON encodes a Kind as its one-character marker (" ", "+", "-")
// so clients do not receive the raw byte value (43 for '+').
func (k Kind) MarshalJSON() ([]byte, error) { return json.Marshal(string(rune(k))) }

// UnmarshalJSON accepts the one-character marker written by MarshalJSON.
func (k *Kind) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	switch s {
	case " ", "+", "-":
		*k = Kind(s[0])
		return nil
	}
	return fmt.Errorf("diff: invalid line kind %q", s)
}

// Line is one line in a hunk. Old and New are 1-based line numbers (0 when the
// line does not exist on that side).
type Line struct {
	Kind Kind   `json:"kind"`
	Old  int    `json:"old,omitempty"`
	New  int    `json:"new,omitempty"`
	Text string `json:"text"`
}

// Hunk is a contiguous group of changes with surrounding context.
type Hunk struct {
	OldStart int    `json:"old_start"`
	OldLines int    `json:"old_lines"`
	NewStart int    `json:"new_start"`
	NewLines int    `json:"new_lines"`
	Lines    []Line `json:"lines"`
}

// Options tune Hunks.
type Options struct {
	Context          int  // lines of context around a change (default 3)
	IgnoreWhitespace bool // compare lines with all whitespace removed
}

type opKind uint8

const (
	opEqual opKind = iota
	opDel
	opIns
)

type op struct {
	kind opKind
	a, b int // index in a (for equal/del), index in b (for equal/ins)
}

// maxEditCost bounds the Myers search; beyond it the middle is treated as a
// full replacement, which is still a valid (if not minimal) script.
const maxEditCost = 4000

// SplitLines splits text into lines without terminators. A trailing newline
// does not produce an empty final line.
func SplitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}

func key(s string, ignoreWS bool) string {
	if !ignoreWS {
		return s
	}
	return strings.Join(strings.Fields(s), "")
}

// script computes an edit script turning a into b.
func script(a, b []string, ignoreWS bool) []op {
	ka := make([]string, len(a))
	kb := make([]string, len(b))
	for i, s := range a {
		ka[i] = key(s, ignoreWS)
	}
	for i, s := range b {
		kb[i] = key(s, ignoreWS)
	}
	var out []op
	pre := 0
	for pre < len(ka) && pre < len(kb) && ka[pre] == kb[pre] {
		out = append(out, op{opEqual, pre, pre})
		pre++
	}
	sa, sb := len(ka), len(kb)
	for sa > pre && sb > pre && ka[sa-1] == kb[sb-1] {
		sa--
		sb--
	}
	mid := myers(ka[pre:sa], kb[pre:sb])
	for _, o := range mid {
		switch o.kind {
		case opEqual:
			out = append(out, op{opEqual, o.a + pre, o.b + pre})
		case opDel:
			out = append(out, op{opDel, o.a + pre, 0})
		case opIns:
			out = append(out, op{opIns, 0, o.b + pre})
		}
	}
	for i, j := sa, sb; i < len(ka); i, j = i+1, j+1 {
		out = append(out, op{opEqual, i, j})
	}
	return out
}

// myers is the classic O(ND) algorithm with a recorded trace.
func myers(a, b []string) []op {
	n, m := len(a), len(b)
	if n == 0 {
		out := make([]op, m)
		for j := range b {
			out[j] = op{opIns, 0, j}
		}
		return out
	}
	if m == 0 {
		out := make([]op, n)
		for i := range a {
			out[i] = op{opDel, i, 0}
		}
		return out
	}
	max := n + m
	if max > maxEditCost {
		max = maxEditCost
	}
	off := max
	v := make([]int, 2*max+2)
	var trace [][]int
	found := -1
outer:
	for d := 0; d <= max; d++ {
		snap := make([]int, len(v))
		copy(snap, v)
		trace = append(trace, snap)
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[off+k-1] < v[off+k+1]) {
				x = v[off+k+1]
			} else {
				x = v[off+k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[off+k] = x
			if x >= n && y >= m {
				found = d
				break outer
			}
		}
	}
	if found < 0 {
		// Too different: replace everything.
		out := make([]op, 0, n+m)
		for i := range a {
			out = append(out, op{opDel, i, 0})
		}
		for j := range b {
			out = append(out, op{opIns, 0, j})
		}
		return out
	}
	// Backtrack.
	var rev []op
	x, y := n, m
	for d := found; d > 0; d-- {
		vv := trace[d]
		k := x - y
		var pk int
		if k == -d || (k != d && vv[off+k-1] < vv[off+k+1]) {
			pk = k + 1
		} else {
			pk = k - 1
		}
		px := vv[off+pk]
		py := px - pk
		for x > px && y > py {
			x--
			y--
			rev = append(rev, op{opEqual, x, y})
		}
		if x == px {
			y--
			rev = append(rev, op{opIns, 0, y})
		} else {
			x--
			rev = append(rev, op{opDel, x, 0})
		}
	}
	for x > 0 && y > 0 {
		x--
		y--
		rev = append(rev, op{opEqual, x, y})
	}
	out := make([]op, len(rev))
	for i := range rev {
		out[len(rev)-1-i] = rev[i]
	}
	return out
}

// Hunks diffs old against new text and returns hunks with context. The text of
// equal lines comes from the new side.
func Hunks(oldText, newText string, opt Options) []Hunk {
	return HunksLines(SplitLines(oldText), SplitLines(newText), opt)
}

// HunksLines is Hunks over pre-split lines.
func HunksLines(a, b []string, opt Options) []Hunk {
	ctx := opt.Context
	if ctx <= 0 {
		ctx = 3
	}
	ops := script(a, b, opt.IgnoreWhitespace)
	// Locate change ranges in ops.
	var hunks []Hunk
	i := 0
	for i < len(ops) {
		for i < len(ops) && ops[i].kind == opEqual {
			i++
		}
		if i >= len(ops) {
			break
		}
		start := i - ctx
		if start < 0 {
			start = 0
		}
		// extend until ctx*2 consecutive equals follow
		end := i
		for end < len(ops) {
			if ops[end].kind != opEqual {
				end++
				continue
			}
			run := 0
			for end+run < len(ops) && ops[end+run].kind == opEqual {
				run++
			}
			if end+run >= len(ops) || run > 2*ctx {
				if run > ctx {
					run = ctx
				}
				end += run
				break
			}
			end += run
		}
		h := buildHunk(ops[start:end], a, b)
		// Positions consumed before the hunk's first op.
		pa, pb := 0, 0
		for _, o := range ops[:start] {
			if o.kind != opIns {
				pa++
			}
			if o.kind != opDel {
				pb++
			}
		}
		h.OldStart, h.NewStart = pa+1, pb+1
		if h.OldLines == 0 {
			h.OldStart = pa
		}
		if h.NewLines == 0 {
			h.NewStart = pb
		}
		hunks = append(hunks, h)
		i = end
	}
	return hunks
}

func buildHunk(ops []op, a, b []string) Hunk {
	var h Hunk
	for _, o := range ops {
		var ln Line
		switch o.kind {
		case opEqual:
			ln = Line{Kind: Context, Old: o.a + 1, New: o.b + 1, Text: b[o.b]}
			h.OldLines++
			h.NewLines++
		case opDel:
			ln = Line{Kind: Del, Old: o.a + 1, Text: a[o.a]}
			h.OldLines++
		case opIns:
			ln = Line{Kind: Add, New: o.b + 1, Text: b[o.b]}
			h.NewLines++
		}
		h.Lines = append(h.Lines, ln)
	}
	return h
}

// Stats counts added and deleted lines in hunks.
func Stats(hunks []Hunk) (added, deleted int) {
	for _, h := range hunks {
		for _, l := range h.Lines {
			switch l.Kind {
			case Add:
				added++
			case Del:
				deleted++
			}
		}
	}
	return
}

// Similarity returns a 0..100 score of how alike two texts are, as the share of
// lines (multiset) they have in common relative to the larger side.
func Similarity(a, b string) int {
	la, lb := SplitLines(a), SplitLines(b)
	if len(la) == 0 && len(lb) == 0 {
		return 100
	}
	counts := map[string]int{}
	for _, l := range la {
		counts[l]++
	}
	common := 0
	for _, l := range lb {
		if counts[l] > 0 {
			counts[l]--
			common++
		}
	}
	max := len(la)
	if len(lb) > max {
		max = len(lb)
	}
	return common * 100 / max
}

// Unified renders hunks as a unified diff body (without file headers).
func Unified(hunks []Hunk) string {
	var sb strings.Builder
	for _, h := range hunks {
		sb.WriteString("@@ -")
		sb.WriteString(rng(h.OldStart, h.OldLines))
		sb.WriteString(" +")
		sb.WriteString(rng(h.NewStart, h.NewLines))
		sb.WriteString(" @@\n")
		for _, l := range h.Lines {
			sb.WriteByte(byte(l.Kind))
			sb.WriteString(l.Text)
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}

func rng(start, n int) string {
	if n == 1 {
		return itoa(start)
	}
	return itoa(start) + "," + itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// EqualMap maps the index of each line of b that is unchanged relative to a to
// its index in a.
func EqualMap(a, b []string) map[int]int {
	m := map[int]int{}
	for _, o := range script(a, b, false) {
		if o.kind == opEqual {
			m[o.b] = o.a
		}
	}
	return m
}
