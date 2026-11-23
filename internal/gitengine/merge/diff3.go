package merge

import (
	"strings"

	"github.com/0funct0ry/clawhammer/internal/gitengine/diff"
)

// splitKeep splits text into lines that keep their terminators, so line endings
// survive a merge byte for byte (§9.5).
func splitKeep(b []byte) []string {
	s := string(b)
	var out []string
	for len(s) > 0 {
		i := strings.IndexByte(s, '\n')
		if i < 0 {
			out = append(out, s)
			break
		}
		out = append(out, s[:i+1])
		s = s[i+1:]
	}
	return out
}

// invert turns the "index in b -> index in a" map of diff.EqualMap into a slice
// indexed by a, -1 where a line has no counterpart.
func invert(m map[int]int, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = -1
	}
	for bi, ai := range m {
		out[ai] = bi
	}
	return out
}

func equalLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Diff3 merges ours and theirs against base line by line. Lines of base kept by both
// sides are anchors; between anchors a side's change wins only when the other side is
// untouched or made the identical change, so overlapping or adjacent edits conflict.
// In a conflicting region the merged text carries ours; no markers are written.
func Diff3(base, ours, theirs []byte) (merged []byte, conflict bool) {
	b, o, t := splitKeep(base), splitKeep(ours), splitKeep(theirs)
	eo := invert(diff.EqualMap(b, o), len(b))
	et := invert(diff.EqualMap(b, t), len(b))
	var out strings.Builder
	emit := func(bc, oc, tc []string) {
		var pick []string
		switch {
		case equalLines(oc, tc):
			pick = oc
		case equalLines(oc, bc):
			pick = tc
		case equalLines(tc, bc):
			pick = oc
		default:
			conflict = true
			pick = oc
		}
		for _, l := range pick {
			out.WriteString(l)
		}
	}
	pb, po, pt := 0, 0, 0
	for i := 0; i <= len(b); i++ {
		oi, ti := len(o), len(t)
		if i < len(b) {
			oi, ti = eo[i], et[i]
			if oi < 0 || ti < 0 {
				continue
			}
		}
		emit(b[pb:i], o[po:oi], t[pt:ti])
		if i < len(b) {
			out.WriteString(b[i])
		}
		pb, po, pt = i+1, oi+1, ti+1
	}
	return []byte(out.String()), conflict
}
