package storage

import (
	"sort"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/storage/filesystem"

	"github.com/0funct0ry/clawhammer/internal/gitengine/diff"
)

// FileDiff is one changed file between two commits.
type FileDiff struct {
	Path    string
	OldPath string // set for renames
	Status  string // A, M, D, R
	OldMode string
	NewMode string
	OldSHA  string
	NewSHA  string
	Binary  bool
	Added   int
	Deleted int
	Hunks   []diff.Hunk
	Lazy    bool // hunks omitted (too large); request the single path
}

// DiffOptions tune Diff.
type DiffOptions struct {
	IgnoreWhitespace bool
	Context          int
	Path             string // only compute hunks for this path
	MaxLines         int    // changed-line threshold above which hunks go lazy (default 3000)
	MaxFiles         int    // file-count threshold above which hunks go lazy (default 300)
}

const (
	maxDiffBlob      = 1 << 20
	renameMinScore   = 50
	renameMaxPairing = 40000
)

// Diff compares two commits (base "" means the empty tree) with rename detection.
func (r *Repo) Diff(base, head string, opt DiffOptions) ([]FileDiff, error) {
	st := r.Storer()
	defer st.Close()
	if opt.MaxLines <= 0 {
		opt.MaxLines = 3000
	}
	if opt.MaxFiles <= 0 {
		opt.MaxFiles = 300
	}
	a, err := flatTree(st, base)
	if err != nil {
		return nil, err
	}
	b, err := flatTree(st, head)
	if err != nil {
		return nil, err
	}
	var files []FileDiff
	var dels, adds []int
	for p, be := range b {
		ae, ok := a[p]
		switch {
		case !ok:
			files = append(files, FileDiff{Path: p, Status: "A", NewMode: be.Mode, NewSHA: be.SHA})
			adds = append(adds, len(files)-1)
		case ae != be:
			files = append(files, FileDiff{Path: p, Status: "M", OldMode: ae.Mode, NewMode: be.Mode, OldSHA: ae.SHA, NewSHA: be.SHA})
		}
	}
	for p, ae := range a {
		if _, ok := b[p]; !ok {
			files = append(files, FileDiff{Path: p, Status: "D", OldMode: ae.Mode, OldSHA: ae.SHA})
			dels = append(dels, len(files)-1)
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	// indexes changed by sorting: recompute.
	dels, adds = dels[:0], adds[:0]
	for i, f := range files {
		switch f.Status {
		case "A":
			adds = append(adds, i)
		case "D":
			dels = append(dels, i)
		}
	}
	files = detectRenames(st, files, dels, adds)

	total := 0
	for i := range files {
		f := &files[i]
		if opt.Path != "" && f.Path != opt.Path {
			// still compute cheap stats? skip; mark lazy for the listing.
			f.Lazy = true
			continue
		}
		fillHunks(st, f, opt)
		total += f.Added + f.Deleted
	}
	if opt.Path == "" && (total > opt.MaxLines || len(files) > opt.MaxFiles) {
		for i := range files {
			files[i].Hunks = nil
			files[i].Lazy = true
		}
	}
	return files, nil
}

type fsStore = filesystem.Storage

func detectRenames(st *fsStore, files []FileDiff, dels, adds []int) []FileDiff {
	if len(dels) == 0 || len(adds) == 0 {
		return files
	}
	used := map[int]bool{}
	renamed := map[int]int{} // add index -> del index
	// exact
	bySHA := map[string][]int{}
	for _, d := range dels {
		bySHA[files[d].OldSHA] = append(bySHA[files[d].OldSHA], d)
	}
	for _, ai := range adds {
		for _, d := range bySHA[files[ai].NewSHA] {
			if !used[d] {
				used[d] = true
				renamed[ai] = d
				break
			}
		}
	}
	// fuzzy
	var restA, restD []int
	for _, ai := range adds {
		if _, ok := renamed[ai]; !ok {
			restA = append(restA, ai)
		}
	}
	for _, d := range dels {
		if !used[d] {
			restD = append(restD, d)
		}
	}
	if len(restA)*len(restD) > 0 && len(restA)*len(restD) <= renameMaxPairing {
		oldText := map[int]string{}
		for _, d := range restD {
			if t, bin, ok := readText(st, files[d].OldSHA); ok && !bin {
				oldText[d] = t
			}
		}
		for _, ai := range restA {
			nt, bin, ok := readText(st, files[ai].NewSHA)
			if !ok || bin {
				continue
			}
			best, bestScore := -1, renameMinScore-1
			for _, d := range restD {
				ot, ok := oldText[d]
				if !ok || used[d] {
					continue
				}
				if s := diff.Similarity(ot, nt); s > bestScore {
					best, bestScore = d, s
				}
			}
			if best >= 0 {
				used[best] = true
				renamed[ai] = best
			}
		}
	}
	if len(renamed) == 0 {
		return files
	}
	out := make([]FileDiff, 0, len(files))
	drop := map[int]bool{}
	for ai, d := range renamed {
		drop[d] = true
		f := files[ai]
		f.Status, f.OldPath, f.OldSHA, f.OldMode = "R", files[d].Path, files[d].OldSHA, files[d].OldMode
		files[ai] = f
	}
	for i, f := range files {
		if !drop[i] {
			out = append(out, f)
		}
	}
	return out
}

func readText(st *fsStore, sha string) (string, bool, bool) {
	if sha == "" {
		return "", false, true
	}
	b, err := readBlob(st, plumbing.NewHash(sha), "", maxDiffBlob)
	if err != nil {
		return "", false, false
	}
	if b.Truncated {
		return "", false, false
	}
	return string(b.Content), b.Binary, true
}

func fillHunks(st *fsStore, f *FileDiff, opt DiffOptions) {
	if f.OldMode == "160000" || f.NewMode == "160000" {
		return
	}
	ot, obin, ook := readText(st, f.OldSHA)
	nt, nbin, nok := readText(st, f.NewSHA)
	if !ook || !nok {
		f.Lazy = true
		return
	}
	if obin || nbin {
		f.Binary = true
		return
	}
	h := diff.Hunks(ot, nt, diff.Options{Context: opt.Context, IgnoreWhitespace: opt.IgnoreWhitespace})
	f.Hunks = h
	f.Added, f.Deleted = diff.Stats(h)
}
