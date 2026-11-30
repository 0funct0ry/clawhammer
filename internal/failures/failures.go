// Package failures turns report files and failing Steps into fingerprinted findings (M15).
//
// Everything here is pure: parsers take bytes and return findings, never touch the filesystem and never panic.
package failures

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Severities, ordered most to least severe.
const (
	SevError   = "error"
	SevWarning = "warning"
	SevNote    = "note"
)

// Kinds of finding.
const (
	KindTest      = "test"
	KindLint      = "lint"
	KindBuild     = "build"
	KindHeuristic = "heuristic"
	KindReport    = "report"
)

// Limits (ELABORATION §4-§6).
const (
	MaxInput     = 20 << 20
	MaxLine      = 1 << 20
	MaxMessage   = 4 << 10
	MaxExcerpt   = 2 << 10
	MaxPerJob    = 500
	MaxBundle    = 2 << 20
	MaxFPLen     = 200
	WorkspaceDir = "/workspace/"
)

// Formats lists the supported report formats.
var Formats = []string{"go-test-json", "junit", "sarif", "tap", "checkstyle", "eslint-json", "cargo-test-json"}

// Finding is one failure, lint result or build error.
type Finding struct {
	Tool        string `json:"tool"`
	Severity    string `json:"severity"`
	Kind        string `json:"kind"`
	Test        string `json:"test,omitempty"`
	Path        string `json:"path,omitempty"`
	Line        int    `json:"line,omitempty"`
	Col         int    `json:"col,omitempty"`
	EndLine     int    `json:"end_line,omitempty"`
	Rule        string `json:"rule,omitempty"`
	Message     string `json:"message"`
	Excerpt     string `json:"excerpt,omitempty"`
	StepIndex   int    `json:"step_index"`
	LogFirst    int    `json:"log_first,omitempty"`
	LogLast     int    `json:"log_last,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	Occurrences int    `json:"occurrences,omitempty"`
}

// SevRank orders severities (lower is more severe).
func SevRank(s string) int {
	switch s {
	case SevError:
		return 0
	case SevWarning:
		return 1
	}
	return 2
}

// Truncate cuts s to at most n bytes on a rune boundary, appending an ellipsis.
func Truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n - len("…")
	if cut < 0 {
		cut = 0
	}
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// clean replaces invalid UTF-8.
func clean(s string) string { return strings.ToValidUTF8(s, "�") }

var (
	driveRe  = regexp.MustCompile(`^[A-Za-z]:[\\/]`)
	quoteRe  = regexp.MustCompile(`"[^"\n]{0,40}"|'[^'\n]{0,40}'|` + "`[^`\n]{0,40}`")
	hexRe    = regexp.MustCompile(`\b(?:0x[0-9a-fA-F]+|[0-9a-fA-F]{6,})\b`)
	digitsRe = regexp.MustCompile(`\d+`)
)

// NormPath makes a repo-relative, forward-slash path or "" when it cannot be trusted.
func NormPath(p string) string {
	p = strings.TrimSpace(clean(p))
	p = strings.TrimPrefix(p, "file://")
	if driveRe.MatchString(p) {
		return ""
	}
	p = strings.ReplaceAll(p, `\`, "/")
	if strings.HasPrefix(p, WorkspaceDir) {
		p = p[len(WorkspaceDir):]
	}
	p = strings.TrimPrefix(p, "./")
	if p == "" || strings.HasPrefix(p, "/") {
		return ""
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return ""
		}
	}
	return p
}

// Normalise collapses volatile parts of a message (quoted literals, ids, numbers) for fingerprints.
func Normalise(msg string) string {
	msg = quoteRe.ReplaceAllString(msg, "'…'")
	msg = hexRe.ReplaceAllStringFunc(msg, func(h string) string {
		if strings.ContainsAny(h, "0123456789") {
			return "<id>"
		}
		return h
	})
	msg = digitsRe.ReplaceAllString(msg, "#")
	return strings.Join(strings.Fields(msg), " ")
}

// Fingerprint computes fingerprint v1 (ELABORATION §5.3).
func Fingerprint(f Finding) string {
	var id string
	switch {
	case f.Kind == KindTest && f.Test != "":
		id = f.Test
	case f.Rule != "" && f.Path != "":
		id = f.Rule + "|" + f.Path + "|" + Normalise(f.Message)
	case f.Path != "":
		id = f.Path + "|" + Normalise(f.Message)
	default:
		id = Normalise(f.Message)
	}
	fp := f.Tool + ":" + id
	if len(fp) > MaxFPLen {
		sum := sha256.Sum256([]byte(fp))
		fp = Truncate(fp, MaxFPLen-17)
		fp = strings.TrimSuffix(fp, "…") + hex.EncodeToString(sum[:8])
	}
	return fp
}

// Finalize cleans, truncates and fingerprints findings, collapses duplicates (counting occurrences),
// orders them error > warning > note (stable, so report order is kept) and applies the per-Job cap.
// The second result is the number of findings dropped by the cap.
func Finalize(in []Finding) ([]Finding, int) {
	seen := map[string]int{}
	var out []Finding
	for _, f := range in {
		f.Message = Truncate(clean(f.Message), MaxMessage)
		f.Excerpt = Truncate(clean(f.Excerpt), MaxExcerpt)
		f.Test, f.Rule = clean(f.Test), clean(f.Rule)
		f.Path = NormPath(f.Path)
		if f.Path == "" {
			f.Line, f.Col, f.EndLine = 0, 0, 0
		}
		if f.Severity == "" {
			f.Severity = SevError
		}
		if f.Fingerprint == "" {
			f.Fingerprint = Fingerprint(f)
		}
		if i, ok := seen[f.Fingerprint]; ok {
			out[i].Occurrences++
			continue
		}
		f.Occurrences = 1
		seen[f.Fingerprint] = len(out)
		out = append(out, f)
	}
	sort.SliceStable(out, func(i, j int) bool { return SevRank(out[i].Severity) < SevRank(out[j].Severity) })
	dropped := 0
	if len(out) > MaxPerJob {
		dropped = len(out) - MaxPerJob
		out = out[:MaxPerJob]
	}
	return out, dropped
}
