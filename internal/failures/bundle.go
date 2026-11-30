package failures

import (
	"encoding/json"
	"sort"
)

// Schema is the bundle schema identifier.
const Schema = "clawhammer.failures/v1"

// RunInfo identifies the Run of a bundle.
type RunInfo struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	SHA    string `json:"sha"`
	Ref    string `json:"ref"`
}

// Summary counts findings. Failed counts distinct test failures plus error findings.
type Summary struct {
	Failed    int `json:"failed"`
	Errors    int `json:"errors"`
	Warnings  int `json:"warnings"`
	Notes     int `json:"notes"`
	Truncated int `json:"truncated"`
}

// LogRef points at stored log lines.
type LogRef struct {
	JobID   string `json:"job_id"`
	Attempt int    `json:"attempt,omitempty"`
	Lines   []int  `json:"lines,omitempty"`
}

// Entry is a finding as shown in bundles.
type Entry struct {
	Tool         string  `json:"tool"`
	Severity     string  `json:"severity"`
	Kind         string  `json:"kind"`
	Test         string  `json:"test,omitempty"`
	Path         string  `json:"path,omitempty"`
	Line         int     `json:"line,omitempty"`
	Col          int     `json:"col,omitempty"`
	EndLine      int     `json:"end_line,omitempty"`
	Rule         string  `json:"rule,omitempty"`
	Message      string  `json:"message"`
	Excerpt      string  `json:"excerpt,omitempty"`
	Step         *int    `json:"step,omitempty"`
	Occurrences  int     `json:"occurrences,omitempty"`
	Fingerprint  string  `json:"fingerprint"`
	FirstSeenRun int     `json:"first_seen_run,omitempty"`
	LogRef       *LogRef `json:"log_ref,omitempty"`
}

// JobInfo describes the Job of a bundle.
type JobInfo struct {
	Key        string            `json:"key"`
	Matrix     map[string]string `json:"matrix,omitempty"`
	Conclusion string            `json:"conclusion"`
	ExitCode   *int              `json:"exit_code"`
}

// StepInfo is the failing Step.
type StepInfo struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
}

// JobBundle is the per-Job failures.json.
type JobBundle struct {
	Schema   string    `json:"schema"`
	Run      RunInfo   `json:"run"`
	Job      JobInfo   `json:"job"`
	Step     *StepInfo `json:"step,omitempty"`
	Summary  Summary   `json:"summary"`
	Failures []Entry   `json:"failures"`
	LogRef   *LogRef   `json:"log_ref,omitempty"`
}

// RunJob is one Job inside the merged Run bundle.
type RunJob struct {
	Key        string            `json:"key"`
	Matrix     map[string]string `json:"matrix,omitempty"`
	JobID      string            `json:"job_id"`
	Conclusion string            `json:"conclusion"`
	ExitCode   *int              `json:"exit_code"`
	Step       *StepInfo         `json:"step,omitempty"`
	Summary    Summary           `json:"summary"`
	Failures   []Entry           `json:"failures"`
	LogRef     *LogRef           `json:"log_ref,omitempty"`
}

// RunBundle is the merged bundle of a Run.
type RunBundle struct {
	Schema  string   `json:"schema"`
	Run     RunInfo  `json:"run"`
	Partial bool     `json:"partial,omitempty"`
	Jobs    []RunJob `json:"jobs"`
	Summary Summary  `json:"summary"`
	Next    string   `json:"next,omitempty"`
}

// SortEntries orders entries canonically: severity, path, line, test, fingerprint.
func SortEntries(es []Entry) {
	sort.SliceStable(es, func(i, j int) bool {
		a, b := es[i], es[j]
		if ra, rb := SevRank(a.Severity), SevRank(b.Severity); ra != rb {
			return ra < rb
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Test != b.Test {
			return a.Test < b.Test
		}
		return a.Fingerprint < b.Fingerprint
	})
}

// Summarize counts entries; truncated is the number dropped by caps.
func Summarize(es []Entry, truncated int) Summary {
	s := Summary{Truncated: truncated}
	for _, e := range es {
		switch e.Severity {
		case SevError:
			s.Errors++
			s.Failed++
		case SevWarning:
			s.Warnings++
		default:
			s.Notes++
		}
	}
	return s
}

// Merge adds up summaries.
func (s Summary) Merge(o Summary) Summary {
	return Summary{s.Failed + o.Failed, s.Errors + o.Errors, s.Warnings + o.Warnings, s.Notes + o.Notes, s.Truncated + o.Truncated}
}

// Canonical marshals v as indented JSON in struct order with a trailing newline (golden-test stable).
func Canonical(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// BuildJobBundle sorts entries, summarises, and enforces the 2 MiB cap by dropping excerpts then trailing entries.
func BuildJobBundle(b JobBundle) ([]byte, JobBundle, error) {
	b.Schema = Schema
	if b.Failures == nil {
		b.Failures = []Entry{}
	}
	SortEntries(b.Failures)
	b.Summary = Summarize(b.Failures, b.Summary.Truncated)
	out, err := Canonical(b)
	for err == nil && len(out) > MaxBundle && len(b.Failures) > 0 {
		dropped := false
		for i := range b.Failures {
			if b.Failures[i].Excerpt != "" {
				b.Failures[i].Excerpt, dropped = "", true
			}
		}
		if !dropped {
			b.Failures = b.Failures[:len(b.Failures)/2]
			b.Summary.Truncated++
		}
		out, err = Canonical(b)
	}
	return out, b, err
}
