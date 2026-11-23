package review

import (
	"errors"
	"sort"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/gitengine/diff"
)

// MapRange follows a 1-based line range of the old file into the new file. It reports
// false (the comment is outdated) when either end was changed or removed, or when the
// range no longer spans the same number of lines.
func MapRange(oldText, newText string, start, end int) (int, int, bool) {
	if start <= 0 {
		start = end
	}
	a, b := diff.SplitLines(oldText), diff.SplitLines(newText)
	if end < 1 || end > len(a) || start > end {
		return 0, 0, false
	}
	back := diff.EqualMap(a, b) // new index -> old index
	fwd := make(map[int]int, len(back))
	for n, o := range back {
		fwd[o] = n
	}
	ns, ok1 := fwd[start-1]
	ne, ok2 := fwd[end-1]
	if !ok1 || !ok2 || ne-ns != end-start {
		return 0, 0, false
	}
	return ns + 1, ne + 1, true
}

// Suggestion extracts the replacement lines of the first ```suggestion fence in body.
func Suggestion(body string) ([]string, bool) {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	for i, l := range lines {
		if strings.TrimSpace(l) != "```suggestion" {
			continue
		}
		var out []string
		for _, r := range lines[i+1:] {
			if strings.TrimSpace(r) == "```" {
				return out, true
			}
			out = append(out, r)
		}
		return nil, false // unterminated fence
	}
	return nil, false
}

// Edit replaces the 1-based inclusive line range Start..End of a file.
type Edit struct {
	Start, End int
	Lines      []string
}

// ErrOverlap means two suggestions touch the same lines.
var ErrOverlap = errors.New("suggestions overlap")

// ApplyEdits applies edits to content (bottom-up so line numbers stay valid) and keeps
// the file's trailing newline. Overlapping or out-of-range edits are rejected.
func ApplyEdits(content string, edits []Edit) (string, error) {
	trailing := strings.HasSuffix(content, "\n")
	lines := diff.SplitLines(content)
	es := append([]Edit(nil), edits...)
	sort.Slice(es, func(i, j int) bool { return es[i].Start > es[j].Start })
	for i, e := range es {
		if e.Start < 1 || e.End < e.Start || e.End > len(lines) {
			return "", errors.New("suggestion is outside the file")
		}
		if i > 0 && es[i-1].Start <= e.End {
			return "", ErrOverlap
		}
		next := append([]string{}, lines[:e.Start-1]...)
		next = append(next, e.Lines...)
		lines = append(next, lines[e.End:]...)
	}
	out := strings.Join(lines, "\n")
	if trailing && len(lines) > 0 {
		out += "\n"
	}
	return out, nil
}
