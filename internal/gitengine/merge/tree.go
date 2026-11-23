package merge

import (
	"bytes"
	"sort"
	"strings"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/storer"

	"github.com/0funct0ry/clawhammer/internal/gitengine/diff"
)

// Conflict kinds (§9.5).
const (
	KindContent      = "content"
	KindAddAdd       = "add_add"
	KindDeleteModify = "delete_modify"
	KindRenameRename = "rename_rename"
	KindRenameDelete = "rename_delete"
	KindMode         = "mode"
	KindBinary       = "binary"
)

// Conflict is one path the engine could not merge. Base, Ours and Theirs are blob
// SHAs ("" when that side has no such file).
type Conflict struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Base   string `json:"base,omitempty"`
	Ours   string `json:"ours,omitempty"`
	Theirs string `json:"theirs,omitempty"`
}

const (
	renameThreshold = 50
	maxMergeBlob    = 16 << 20
)

func isBinary(b []byte) bool {
	n := len(b)
	if n > 8000 {
		n = 8000
	}
	return bytes.IndexByte(b[:n], 0) >= 0
}

func hs(e entry, ok bool) string {
	if !ok {
		return ""
	}
	return e.Hash.String()
}

// detectRenames pairs paths deleted from base with paths added in side: identical blobs
// first, then the most similar text blobs at or above 50 %.
func detectRenames(st storer.EncodedObjectStorer, base, side flat) map[string]string {
	var dels, adds []string
	for p := range base {
		if _, ok := side[p]; !ok {
			dels = append(dels, p)
		}
	}
	for p := range side {
		if _, ok := base[p]; !ok {
			adds = append(adds, p)
		}
	}
	sort.Strings(dels)
	sort.Strings(adds)
	out := map[string]string{}
	usedAdd := map[string]bool{}
	for _, d := range dels {
		for _, a := range adds {
			if !usedAdd[a] && side[a].Hash == base[d].Hash && side[a].Mode == base[d].Mode {
				out[d] = a
				usedAdd[a] = true
				break
			}
		}
	}
	type cand struct {
		d, a  string
		score int
	}
	var cs []cand
	for _, d := range dels {
		if _, ok := out[d]; ok || base[d].Mode == filemode.Submodule || base[d].Mode == filemode.Symlink {
			continue
		}
		db, err := readBlob(st, base[d].Hash)
		if err != nil || isBinary(db) || len(db) > maxMergeBlob {
			continue
		}
		for _, a := range adds {
			if usedAdd[a] || side[a].Mode == filemode.Submodule || side[a].Mode == filemode.Symlink {
				continue
			}
			ab, err := readBlob(st, side[a].Hash)
			if err != nil || isBinary(ab) || len(ab) > maxMergeBlob {
				continue
			}
			if s := diff.Similarity(string(db), string(ab)); s >= renameThreshold {
				cs = append(cs, cand{d, a, s})
			}
		}
	}
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].score > cs[j].score })
	for _, c := range cs {
		if _, ok := out[c.d]; ok || usedAdd[c.a] {
			continue
		}
		out[c.d] = c.a
		usedAdd[c.a] = true
	}
	return out
}

func locate(p string, side flat, ren map[string]string) (path string, e entry, renamed, ok bool) {
	if e, ok := side[p]; ok {
		return p, e, false, true
	}
	if np, ok := ren[p]; ok {
		return np, side[np], true, true
	}
	return "", entry{}, false, false
}

// mergeEntry merges one path present on both sides. kind is "" when clean; on conflict
// the returned entry is ours.
func mergeEntry(st storer.EncodedObjectStorer, be, oe, te entry) (entry, string) {
	if oe == te {
		return oe, ""
	}
	if oe == be {
		return te, ""
	}
	if te == be {
		return oe, ""
	}
	mode := oe.Mode
	switch {
	case oe.Mode == te.Mode:
	case oe.Mode == be.Mode:
		mode = te.Mode
	case te.Mode == be.Mode:
		mode = oe.Mode
	default:
		return oe, KindMode
	}
	switch {
	case oe.Hash == te.Hash:
		return entry{mode, oe.Hash}, ""
	case oe.Hash == be.Hash:
		return entry{mode, te.Hash}, ""
	case te.Hash == be.Hash:
		return entry{mode, oe.Hash}, ""
	}
	if mode == filemode.Symlink || mode == filemode.Submodule {
		return oe, KindContent
	}
	bb, e1 := readBlob(st, be.Hash)
	ob, e2 := readBlob(st, oe.Hash)
	tb, e3 := readBlob(st, te.Hash)
	if e1 != nil || e2 != nil || e3 != nil {
		return oe, KindContent
	}
	if isBinary(bb) || isBinary(ob) || isBinary(tb) {
		return oe, KindBinary
	}
	if len(bb) > maxMergeBlob || len(ob) > maxMergeBlob || len(tb) > maxMergeBlob {
		return oe, KindContent
	}
	merged, conflict := Diff3(bb, ob, tb)
	if conflict {
		return oe, KindContent
	}
	h, err := writeBlob(st, merged)
	if err != nil {
		return oe, KindContent
	}
	return entry{mode, h}, ""
}

// mergeFlat is the three-way tree merge by path.
func mergeFlat(st storer.EncodedObjectStorer, B, O, T flat) (flat, []Conflict) {
	res := flat{}
	var conf []Conflict
	renO, renT := detectRenames(st, B, O), detectRenames(st, B, T)
	handledO, handledT := map[string]bool{}, map[string]bool{}
	paths := make([]string, 0, len(B))
	for p := range B {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		be := B[p]
		op, oe, oren, oOK := locate(p, O, renO)
		tp, te, tren, tOK := locate(p, T, renT)
		if oOK {
			handledO[op] = true
		}
		if tOK {
			handledT[tp] = true
		}
		switch {
		case !oOK && !tOK:
		case !oOK || !tOK:
			kept, keptPath, renamed := oe, op, oren
			if !oOK {
				kept, keptPath, renamed = te, tp, tren
			}
			if kept == be && !renamed {
				continue // deleted on one side, untouched on the other
			}
			kind := KindDeleteModify
			if renamed {
				kind = KindRenameDelete
			}
			res[keptPath] = kept
			c := Conflict{Path: keptPath, Kind: kind, Base: be.Hash.String()}
			if oOK {
				c.Ours = kept.Hash.String()
			} else {
				c.Theirs = kept.Hash.String()
			}
			conf = append(conf, c)
		default:
			path := p
			switch {
			case oren && tren && op != tp:
				res[op], res[tp] = oe, te
				conf = append(conf, Conflict{Path: p, Kind: KindRenameRename, Base: be.Hash.String(), Ours: oe.Hash.String(), Theirs: te.Hash.String()})
				continue
			case oren:
				path = op
			case tren:
				path = tp
			}
			e, kind := mergeEntry(st, be, oe, te)
			res[path] = e
			if kind != "" {
				conf = append(conf, Conflict{Path: path, Kind: kind, Base: be.Hash.String(), Ours: oe.Hash.String(), Theirs: te.Hash.String()})
			}
		}
	}
	addPaths := func(side flat) []string {
		var out []string
		for p := range side {
			out = append(out, p)
		}
		sort.Strings(out)
		return out
	}
	for _, p := range addPaths(O) {
		if _, inB := B[p]; inB || handledO[p] {
			continue
		}
		oe := O[p]
		te, inT := T[p]
		switch {
		case !inT:
			res[p] = oe
		case handledT[p] || oe != te:
			if !handledT[p] {
				res[p] = oe
			}
			conf = append(conf, Conflict{Path: p, Kind: KindAddAdd, Ours: oe.Hash.String(), Theirs: te.Hash.String()})
		default:
			res[p] = oe
		}
	}
	for _, p := range addPaths(T) {
		if _, inB := B[p]; inB || handledT[p] {
			continue
		}
		if _, inO := O[p]; inO {
			continue
		}
		res[p] = T[p]
	}
	// A file that is also a directory prefix cannot be written as a tree: keep the
	// directory, report the file.
	for p := range res {
		parts := strings.Split(p, "/")
		for i := 1; i < len(parts); i++ {
			pre := strings.Join(parts[:i], "/")
			if e, ok := res[pre]; ok {
				conf = append(conf, Conflict{Path: pre, Kind: KindAddAdd, Ours: hs(e, true)})
				delete(res, pre)
			}
		}
	}
	sort.SliceStable(conf, func(i, j int) bool { return conf[i].Path < conf[j].Path })
	return res, conf
}

var emptyTree = plumbing.NewHash("4b825dc642cb6eb9a060e54bf8d69288fbee4904")
