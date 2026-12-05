// Package grep searches the files of one commit without a worktree (SPEC §7.2).
//
// It walks the commit's tree through a Source, matches RE2 or fixed strings,
// skips binary and oversized files, honours include/exclude globs, returns hits
// in deterministic (path, line) order and stops at a hard budget. It never
// runs git.
package grep

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
	"github.com/0funct0ry/clawhammer/internal/glob"
)

// Source is the part of a Repository the search needs (storage.Repo satisfies it).
type Source interface {
	Files(commit string, max int) ([]string, error)
	Blob(commit, path string, max int64) (storage.BlobData, error)
}

// Defaults of the contract (D7).
const (
	DefaultMaxHits  = 50
	MaxHitsCap      = 200
	DefaultBudget   = 10 * time.Second
	DefaultMaxFiles = 20000
	DefaultMaxSize  = 1 << 20
	MaxText         = 200
	workers         = 2
)

// ErrPattern marks an invalid pattern, glob or option (an invalid argument).
var ErrPattern = errors.New("invalid search pattern")

// Options describe one search. Zero values take the defaults above.
type Options struct {
	Pattern     string
	Fixed       bool
	IgnoreCase  bool
	Include     []string
	Exclude     []string
	Context     int // lines before/after, 0-3
	MaxHits     int
	Budget      time.Duration
	MaxFiles    int
	MaxFileSize int64
}

// Hit is one matching line.
type Hit struct {
	Path   string   `json:"path"`
	Line   int      `json:"line"`
	Text   string   `json:"text"`
	Before []string `json:"before,omitempty"`
	After  []string `json:"after,omitempty"`
}

// Result is the outcome; Truncated carries the reason a search stopped early.
type Result struct {
	Hits         []Hit
	Truncated    bool
	Reason       string
	FilesScanned int
}

// Search runs the search at commit.
func Search(ctx context.Context, src Source, commit string, o Options) (*Result, error) {
	if o.Pattern == "" {
		return nil, fmt.Errorf("%w: pattern is empty", ErrPattern)
	}
	pat := o.Pattern
	if o.Fixed {
		pat = regexp.QuoteMeta(pat)
	}
	if o.IgnoreCase {
		pat = "(?i)" + pat
	}
	re, err := regexp.Compile(pat)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPattern, err)
	}
	for _, g := range append(append([]string{}, o.Include...), o.Exclude...) {
		if err := glob.Valid(g); err != nil {
			return nil, fmt.Errorf("%w: glob %q: %v", ErrPattern, g, err)
		}
	}
	if o.Context < 0 || o.Context > 3 {
		return nil, fmt.Errorf("%w: context must be 0-3", ErrPattern)
	}
	maxHits := o.MaxHits
	if maxHits <= 0 {
		maxHits = DefaultMaxHits
	}
	maxHits = min(maxHits, MaxHitsCap)
	budget := o.Budget
	if budget <= 0 {
		budget = DefaultBudget
	}
	maxFiles := o.MaxFiles
	if maxFiles <= 0 {
		maxFiles = DefaultMaxFiles
	}
	maxSize := o.MaxFileSize
	if maxSize <= 0 {
		maxSize = DefaultMaxSize
	}

	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()

	paths, err := src.Files(commit, maxFiles+1)
	if err != nil {
		return nil, err
	}
	res := &Result{}
	if len(paths) > maxFiles {
		paths, res.Truncated, res.Reason = paths[:maxFiles], true, fmt.Sprintf("file limit %d reached", maxFiles)
	}
	sort.Strings(paths)
	var todo []string
	for _, p := range paths {
		if len(o.Include) > 0 && !glob.MatchList(o.Include, p) {
			continue
		}
		if len(o.Exclude) > 0 && glob.MatchList(o.Exclude, p) {
			continue
		}
		todo = append(todo, p)
	}

	slots := make([]chan []Hit, len(todo))
	for i := range slots {
		slots[i] = make(chan []Hit, 1)
	}
	idx := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range idx {
				slots[i] <- scanFile(ctx, src, commit, todo[i], re, o.Context, maxSize)
			}
		}()
	}
	go func() {
		defer close(idx)
		for i := range todo {
			select {
			case idx <- i:
			case <-ctx.Done():
				for j := i; j < len(todo); j++ {
					slots[j] <- nil // unblock the collector
				}
				return
			}
		}
	}()

	done := false
	for i := range todo {
		hits := <-slots[i]
		if done {
			continue
		}
		res.FilesScanned++
		for _, h := range hits {
			if len(res.Hits) == maxHits {
				res.Truncated, res.Reason = true, fmt.Sprintf("max_hits %d reached", maxHits)
				done = true
				cancel()
				break
			}
			res.Hits = append(res.Hits, h)
		}
		if !done && ctx.Err() != nil {
			res.Truncated, res.Reason = true, "time budget exhausted"
			done = true
		}
	}
	wg.Wait()
	if !done && ctx.Err() == context.DeadlineExceeded && res.FilesScanned < len(todo) {
		res.Truncated, res.Reason = true, "time budget exhausted"
	}
	return res, nil
}

func scanFile(ctx context.Context, src Source, commit, path string, re *regexp.Regexp, n int, maxSize int64) []Hit {
	if ctx.Err() != nil {
		return nil
	}
	b, err := src.Blob(commit, path, maxSize)
	if err != nil || b.Binary || b.Truncated || b.Size > maxSize {
		return nil
	}
	lines := strings.Split(strings.TrimSuffix(string(b.Content), "\n"), "\n")
	var hits []Hit
	for i, l := range lines {
		l = strings.TrimSuffix(l, "\r")
		if !re.MatchString(l) {
			continue
		}
		h := Hit{Path: path, Line: i + 1, Text: cut(l)}
		for j := max(0, i-n); j < i; j++ {
			h.Before = append(h.Before, cut(strings.TrimSuffix(lines[j], "\r")))
		}
		for j := i + 1; j <= min(len(lines)-1, i+n); j++ {
			h.After = append(h.After, cut(strings.TrimSuffix(lines[j], "\r")))
		}
		hits = append(hits, h)
	}
	return hits
}

func cut(s string) string {
	if len(s) <= MaxText {
		return s
	}
	n := MaxText
	for n > 0 && s[n]&0xC0 == 0x80 {
		n--
	}
	return s[:n] + "…"
}
