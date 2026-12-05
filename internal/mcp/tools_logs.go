package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/failures"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
)

// MaxFailureEntries caps a failure bundle (SPEC §15).
const MaxFailureEntries = 50

// FormatLogRef renders M15's LogRef struct as `job/<id>/attempt/<n>/lines/<from>-<to>`
// (M15 defined only the struct; ADR 0015 / Q-M19-3).
func FormatLogRef(r failures.LogRef) string {
	s := "job/" + r.JobID
	if r.Attempt > 0 {
		s += "/attempt/" + strconv.Itoa(r.Attempt)
	}
	if len(r.Lines) == 2 {
		s += fmt.Sprintf("/lines/%d-%d", r.Lines[0], r.Lines[1])
	}
	return s
}

var logRefRE = regexp.MustCompile(`^job/([A-Za-z0-9_-]+)(?:/attempt/(\d+))?(?:/lines/(\d+)-(\d+))?$`)

// ParseLogRef is the inverse of FormatLogRef.
func ParseLogRef(s string) (failures.LogRef, bool) {
	m := logRefRE.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return failures.LogRef{}, false
	}
	r := failures.LogRef{JobID: m[1]}
	r.Attempt, _ = strconv.Atoi(m[2])
	if m[3] != "" {
		a, _ := strconv.Atoi(m[3])
		b, _ := strconv.Atoi(m[4])
		r.Lines = []int{a, b}
	}
	return r, true
}

// rewriteLogRefs replaces every {"log_ref":{job_id,attempt,lines}} object by its string form.
func rewriteLogRefs(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if m, ok := val.(map[string]any); ok && k == "log_ref" {
				ref := failures.LogRef{}
				ref.JobID, _ = m["job_id"].(string)
				if a, ok := m["attempt"].(float64); ok {
					ref.Attempt = int(a)
				}
				if ls, ok := m["lines"].([]any); ok && len(ls) == 2 {
					a, _ := ls[0].(float64)
					b, _ := ls[1].(float64)
					ref.Lines = []int{int(a), int(b)}
				}
				x[k] = FormatLogRef(ref)
				continue
			}
			rewriteLogRefs(val)
		}
	case []any:
		for _, e := range x {
			rewriteLogRefs(e)
		}
	}
}

// bundleView converts a failure bundle to its MCP form (log_ref as a string).
func bundleView(b *failures.RunBundle) (map[string]any, error) {
	raw, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	rewriteLogRefs(m)
	return m, nil
}

type failuresArgs struct {
	RepoArgs
	Number   int    `json:"number" jsonschema:"Run number"`
	Job      string `json:"job,omitempty" jsonschema:"only this Job (key or id)"`
	Severity string `json:"severity,omitempty" jsonschema:"minimum severity: error, warning or note"`
	OnlyNew  bool   `json:"only_new,omitempty" jsonschema:"only failures not seen in earlier Runs"`
	Limit    int    `json:"limit,omitempty" jsonschema:"max entries, default and max 50"`
}

func runFailures() *Tool {
	return &Tool{
		Name: "run_failures", Group: GroupCICD, Title: "What failed in a Run",
		Description: "Structured failures of a Run (max 50 entries, severity then file) with a log_ref per entry to read context with job_log. Start here, not with raw logs.",
		RESTOp:      "GET /repos/{owner}/{name}/runs/{n}/failures", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: failuresArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a failuresArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			switch a.Severity {
			case "", "error", "warning", "note":
			default:
				return nil, invalidArg("severity must be one of: error, warning, note")
			}
			r, err := c.Env.runsRepo(ctx, c.P, a.Owner, a.Repo)
			if err != nil {
				return nil, err
			}
			return c.Env.runFailureBundle(ctx, r, a.Number, a.Job, a.Severity, a.OnlyNew, a.Limit)
		},
	}
}

// runFailureBundle is shared by run_failures, the failures resource and the fix-failing-run prompt.
func (e *Env) runFailureBundle(ctx context.Context, r *domain.Repo, number int, job, sev string, onlyNew bool, limit int) (map[string]any, error) {
	q := e.Store.Q()
	run, err := q.RunByNumber(ctx, r.ID, number)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > MaxFailureEntries {
		limit = MaxFailureEntries
	}
	b, err := runsvc.BuildRunBundle(ctx, q, run, runsvc.FailureFilter{Job: job, MinSeverity: sev, OnlyNew: onlyNew, Limit: limit})
	if err != nil {
		return nil, err
	}
	return bundleView(b)
}

// Log caps (D6g).
const (
	maxLogLines = 400
	maxLogBytes = 32 << 10
	maxLogChars = 500
	grepContext = 2
	maxGrepScan = 20000
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07]*\x07`)

type jobLogArgs struct {
	JobID   string `json:"job_id,omitempty" jsonschema:"Job id (from run_get); or pass log_ref"`
	Attempt int    `json:"attempt,omitempty" jsonschema:"default the latest attempt"`
	LogRef  string `json:"log_ref,omitempty" jsonschema:"a log_ref from run_failures: reads that range"`
	Start   int    `json:"start,omitempty" jsonschema:"first line, 1-based"`
	End     int    `json:"end,omitempty" jsonschema:"last line, inclusive"`
	Tail    int    `json:"tail,omitempty" jsonschema:"last N lines (instead of start/end)"`
	Step    *int   `json:"step,omitempty" jsonschema:"only lines of this Step index"`
	Grep    string `json:"grep,omitempty" jsonschema:"RE2 regex: return matching lines with 2 lines of context"`
}

type logView struct {
	JobID         string   `json:"job_id"`
	Attempt       int      `json:"attempt"`
	TotalLines    int64    `json:"total_lines"`
	StartLine     int      `json:"start_line,omitempty"`
	Lines         []string `json:"lines"`
	NextStartLine int      `json:"next_start_line,omitempty"`
	Matches       int      `json:"matches,omitempty"`
	Complete      bool     `json:"complete,omitempty"`
	Truncated     bool     `json:"truncated,omitempty"`
	Hint          string   `json:"hint,omitempty"`
}

func cleanLine(s string) string {
	s = ansiRE.ReplaceAllString(s, "")
	s = strings.TrimRight(s, "\r\n")
	if utf8.RuneCountInString(s) > maxLogChars {
		s = string([]rune(s)[:maxLogChars]) + "…"
	}
	return s
}

func jobLog() *Tool {
	return &Tool{
		Name: "job_log", Group: GroupCICD, Title: "Read a Job log",
		Description: "Read a Job's log by line range, tail, log_ref, or grep with context. Max 400 lines / 32 KiB per call; ANSI stripped, secrets already masked. Returns next_start_line.",
		RESTOp:      "GET /jobs/{id}/logs", Scopes: []string{domain.ScopeRepoRead}, ReadOnly: true, Idempotent: true,
		Args: jobLogArgs{},
		Run: func(ctx context.Context, c *Call) (any, error) {
			var a jobLogArgs
			if err := c.Decode(&a); err != nil {
				return nil, err
			}
			if a.LogRef != "" {
				ref, ok := ParseLogRef(a.LogRef)
				if !ok {
					return nil, invalidArg("log_ref must look like job/<id>/attempt/<n>/lines/<from>-<to>")
				}
				a.JobID = ref.JobID
				if a.Attempt == 0 {
					a.Attempt = ref.Attempt
				}
				if len(ref.Lines) == 2 && a.Start == 0 && a.End == 0 && a.Tail == 0 {
					a.Start, a.End = max(1, ref.Lines[0]-grepContext), ref.Lines[1]+grepContext
				}
			}
			if a.JobID == "" {
				return nil, invalidArg("job_id or log_ref is required")
			}
			if a.Start < 0 || a.End < 0 || a.Tail < 0 || (a.End != 0 && a.End < max(a.Start, 1)) {
				return nil, invalidArg("start, end and tail must be positive with end >= start")
			}
			var re *regexp.Regexp
			if a.Grep != "" {
				var err error
				if re, err = regexp.Compile(a.Grep); err != nil {
					return nil, invalidArg("grep: invalid RE2 pattern: " + err.Error())
				}
			}
			q := c.Env.Store.Q()
			j, _, r, err := runsvc.JobTarget(ctx, q, c.Env.canReadRepo(ctx, c.P), a.JobID)
			if err != nil {
				return nil, err
			}
			if err := c.P.checkScope(domain.ScopeRepoRead, r.ID); err != nil {
				return nil, err
			}
			attempt := a.Attempt
			if attempt <= 0 {
				attempt = j.Attempt
			}
			out := logView{JobID: j.ID, Attempt: attempt, TotalLines: j.LogLines, Lines: []string{}}
			start := max(a.Start, 1)
			if a.Tail > 0 {
				start = int(max(1, j.LogLines-int64(a.Tail)+1))
			}
			end := a.End
			if end == 0 {
				end = 1 << 30
			}
			if a.Tail > 0 {
				end = 1 << 30
			}
			out.StartLine = start
			if re != nil {
				return c.Env.grepLog(ctx, j.ID, attempt, start, end, a.Step, re, out)
			}
			after, size := start-1, 0
			for len(out.Lines) < maxLogLines {
				batch, err := c.Env.Logs.Read(ctx, j.ID, attempt, after, min(maxLogLines-len(out.Lines), 1000))
				if err != nil {
					return nil, err
				}
				if len(batch) == 0 {
					break
				}
				for _, ln := range batch {
					after = ln.N
					if ln.N > end {
						out.Complete = true
						return finishLog(out, j.LogLines, a), nil
					}
					if a.Step != nil && ln.Step != *a.Step {
						continue
					}
					text := strconv.Itoa(ln.N) + ": " + cleanLine(ln.Text)
					if size+len(text)+1 > maxLogBytes && len(out.Lines) > 0 {
						out.NextStartLine = ln.N
						out.Truncated = true
						return finishLog(out, j.LogLines, a), nil
					}
					size += len(text) + 1
					out.Lines = append(out.Lines, text)
				}
			}
			if len(out.Lines) >= maxLogLines {
				out.NextStartLine = after + 1
				out.Truncated = true
			}
			return finishLog(out, j.LogLines, a), nil
		},
	}
}

func finishLog(out logView, total int64, a jobLogArgs) logView {
	if out.NextStartLine > 0 && int64(out.NextStartLine) > total && total > 0 {
		out.NextStartLine = 0
		out.Truncated = false
	}
	if len(out.Lines) == 0 && total > 0 && a.Step == nil {
		out.Hint = "no lines in that range; the log may have expired or the range is past the end"
	}
	if out.NextStartLine == 0 {
		out.Complete = true
	}
	return out
}

// grepLog scans the range (bounded) and returns matches with ±2 lines of context.
func (e *Env) grepLog(ctx context.Context, jobID string, attempt, start, end int, step *int, re *regexp.Regexp, out logView) (any, error) {
	type row struct {
		n    int
		text string
		hit  bool
	}
	var rows []row
	after, scanned := start-1, 0
	for scanned < maxGrepScan {
		batch, err := e.Logs.Read(ctx, jobID, attempt, after, 1000)
		if err != nil {
			return nil, err
		}
		if len(batch) == 0 {
			break
		}
		for _, ln := range batch {
			after = ln.N
			if ln.N > end {
				batch = nil
				break
			}
			if step != nil && ln.Step != *step {
				continue
			}
			t := cleanLine(ln.Text)
			rows = append(rows, row{n: ln.N, text: t, hit: re.MatchString(t)})
			scanned++
		}
		if batch == nil {
			break
		}
	}
	if scanned >= maxGrepScan {
		out.Hint = fmt.Sprintf("scanned the first %d lines of the range; narrow it with start/end for the rest", maxGrepScan)
	}
	include := make([]bool, len(rows))
	for i, r := range rows {
		if !r.hit {
			continue
		}
		out.Matches++
		for k := max(0, i-grepContext); k <= min(len(rows)-1, i+grepContext); k++ {
			include[k] = true
		}
	}
	size, last := 0, -2
	for i, r := range rows {
		if !include[i] {
			continue
		}
		text := strconv.Itoa(r.n) + ": " + r.text
		if i > last+1 && len(out.Lines) > 0 {
			text = "--\n" + text
		}
		if len(out.Lines) >= maxLogLines || size+len(text)+1 > maxLogBytes {
			out.NextStartLine, out.Truncated = r.n, true
			break
		}
		size += len(text) + 1
		out.Lines = append(out.Lines, text)
		last = i
	}
	out.Complete = !out.Truncated
	return out, nil
}
