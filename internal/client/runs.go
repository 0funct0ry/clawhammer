package client

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/cliexit"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// RunStep, RunJob and RunInfo mirror the Run documents of the REST API.
type RunStep struct {
	Idx        int    `json:"idx"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
}

// RunJob is one Job of a Run.
type RunJob struct {
	ID         string    `json:"id"`
	Key        string    `json:"key"`
	Instance   string    `json:"instance_id"`
	Name       string    `json:"name"`
	Attempt    int       `json:"attempt"`
	Status     string    `json:"status"`
	Conclusion string    `json:"conclusion"`
	Reason     string    `json:"reason"`
	Steps      []RunStep `json:"steps"`
}

// RunInfo is a Run as returned by the API.
type RunInfo struct {
	ID           string   `json:"id"`
	Owner        string   `json:"owner"`
	Repo         string   `json:"repo"`
	Number       int      `json:"number"`
	Pipeline     string   `json:"pipeline"`
	PipelineName string   `json:"pipeline_name"`
	Title        string   `json:"title"`
	Trigger      string   `json:"trigger"`
	Ref          string   `json:"ref"`
	SHA          string   `json:"sha"`
	Status       string   `json:"status"`
	Conclusion   string   `json:"conclusion"`
	Approval     string   `json:"approval"`
	QueuedReason string   `json:"queued_reason"`
	StartedAt    string   `json:"started_at"`
	CompletedAt  string   `json:"completed_at"`
	Jobs         []RunJob `json:"jobs"`
}

// State is the one combined label of a Run: its conclusion once completed, else its status.
func (r RunInfo) State() string { return combined(r.Status, r.Conclusion) }

func combined(status, conclusion string) string {
	if status == "completed" && conclusion != "" {
		return conclusion
	}
	return status
}

func runPath(owner, name string, n int, rest string) string {
	return "/repos/" + esc(owner) + "/" + esc(name) + "/runs/" + strconv.Itoa(n) + rest
}

func refName(ref string) string {
	if m := regexp.MustCompile(`^refs/pull/(\d+)/`).FindStringSubmatch(ref); m != nil {
		return "#" + m[1]
	}
	return strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/tags/")
}

func dur(start, end string) string {
	s, err := time.Parse(time.RFC3339Nano, start)
	if err != nil {
		return ""
	}
	e := time.Now()
	if t, err := time.Parse(time.RFC3339Nano, end); err == nil {
		e = t
	}
	d := int(e.Sub(s).Seconds())
	if d < 60 {
		return fmt.Sprintf("%ds", d)
	}
	return fmt.Sprintf("%dm%02ds", d/60, d%60)
}

// RunList lists a Repository's Runs, newest first.
func RunList(ctx context.Context, hostFlag, repoSlug, pipeline, branch, status string, limit int, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	owner, name, err := SplitRepo(repoSlug)
	if err != nil {
		return err
	}
	q := url.Values{}
	if pipeline != "" {
		q.Set("pipeline", pipeline)
	}
	if branch != "" {
		q.Set("ref", "refs/heads/"+branch)
	}
	switch status {
	case "":
	case "queued", "running":
		q.Set("status", status)
	default:
		q.Set("conclusion", status)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	path := "/repos/" + esc(owner) + "/" + esc(name) + "/runs"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out struct {
		Runs []RunInfo `json:"runs"`
	}
	if err := s.Client.Do(ctx, "GET", path, nil, &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) {
		rows := make([][]string, 0, len(out.Runs))
		for _, r := range out.Runs {
			rows = append(rows, []string{"#" + strconv.Itoa(r.Number), r.State(), r.Pipeline, r.Title, refName(r.Ref), r.Trigger, dur(r.StartedAt, r.CompletedAt)})
		}
		output.Table(w, []string{"RUN", "STATUS", "PIPELINE", "TITLE", "REF", "TRIGGER", "DURATION"}, rows)
	})
}

func getRun(ctx context.Context, s *Session, owner, name string, n int) (*RunInfo, error) {
	var r RunInfo
	if err := s.Client.Do(ctx, "GET", runPath(owner, name, n, ""), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// RunView prints one Run with its Jobs.
func RunView(ctx context.Context, hostFlag, repoSlug string, n int, w io.Writer, o output.Options) error {
	s, owner, name, err := connectRepo(hostFlag, repoSlug)
	if err != nil {
		return err
	}
	r, err := getRun(ctx, s, owner, name, n)
	if err != nil {
		return err
	}
	return output.Print(w, o, r, func(w io.Writer) {
		fmt.Fprintf(w, "%s #%d: %s\n", r.PipelineName, r.Number, r.Title)
		fmt.Fprintf(w, "Status:  %s", r.State())
		if r.QueuedReason != "" {
			fmt.Fprintf(w, " (%s)", r.QueuedReason)
		}
		fmt.Fprintf(w, "\nTrigger: %s on %s at %.7s\n", r.Trigger, refName(r.Ref), r.SHA)
		if d := dur(r.StartedAt, r.CompletedAt); d != "" {
			fmt.Fprintf(w, "Duration: %s\n", d)
		}
		fmt.Fprintln(w)
		rows := make([][]string, 0, len(r.Jobs))
		for _, j := range r.Jobs {
			label := j.Name
			if label == "" {
				label = j.Key
			}
			rows = append(rows, []string{label, combined(j.Status, j.Conclusion), j.ID, j.Reason})
		}
		output.Table(w, []string{"JOB", "STATUS", "ID", "NOTE"}, rows)
	})
}

func connectRepo(hostFlag, repoSlug string) (*Session, string, string, error) {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return nil, "", "", err
	}
	owner, name, err := SplitRepo(repoSlug)
	return s, owner, name, err
}

var ansiRE = regexp.MustCompile("\x1b\\[[0-9;?]*[ -/]*[@-~]|\x1b\\][^\x07\x1b]*(\x07|\x1b\\\\)|\x1b[@-Z\\\\-_]")

// StripANSI removes terminal escape sequences.
func StripANSI(s string) string { return ansiRE.ReplaceAllString(s, "") }

// IsTerminal reports whether w is a character device (ANSI is kept only there).
func IsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func selectJobs(r *RunInfo, key string) ([]RunJob, error) {
	if key == "" {
		return r.Jobs, nil
	}
	var out []RunJob
	for _, j := range r.Jobs {
		if j.Key == key || j.Instance == key || j.ID == key || j.Name == key {
			out = append(out, j)
		}
	}
	if len(out) == 0 {
		keys := make([]string, 0, len(r.Jobs))
		for _, j := range r.Jobs {
			keys = append(keys, j.Key)
		}
		return nil, fmt.Errorf("no Job %q in Run #%d (Jobs: %s)", key, r.Number, strings.Join(keys, ", "))
	}
	return out, nil
}

// RunLogs prints a Run's logs as plain text (ANSI kept only on a terminal). With follow it tails a
// single running Job over SSE and reconnects with Last-Event-ID until the Job ends.
func RunLogs(ctx context.Context, hostFlag, repoSlug string, n int, jobKey string, follow bool, w io.Writer) error {
	s, owner, name, err := connectRepo(hostFlag, repoSlug)
	if err != nil {
		return err
	}
	r, err := getRun(ctx, s, owner, name, n)
	if err != nil {
		return err
	}
	jobs, err := selectJobs(r, jobKey)
	if err != nil {
		return err
	}
	if len(jobs) == 0 {
		return fmt.Errorf("Run #%d has no Jobs yet", n)
	}
	keep := IsTerminal(w)
	if follow {
		if len(jobs) != 1 {
			return fmt.Errorf("--follow tails one Job; choose one with --job (%d Jobs match)", len(jobs))
		}
		return followJob(ctx, s, jobs[0].ID, keep, w)
	}
	for _, j := range jobs {
		if len(jobs) > 1 {
			fmt.Fprintf(w, "=== %s (%s) ===\n", firstNonEmpty(j.Name, j.Key), combined(j.Status, j.Conclusion))
		}
		q := ""
		if keep {
			q = "?ansi=1"
		}
		res, err := s.Client.Stream(ctx, "/jobs/"+esc(j.ID)+"/logs.txt"+q, nil)
		if err != nil {
			return err
		}
		_, cerr := io.Copy(w, res.Body)
		res.Body.Close()
		if cerr != nil {
			return cerr
		}
	}
	return nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// followJob tails the SSE stream of one Job. Dropped connections resume after the last printed line.
func followJob(ctx context.Context, s *Session, jobID string, keep bool, w io.Writer) error {
	last, retries := 0, 0
	for {
		hdr := map[string]string{"Accept": "text/event-stream"}
		if last > 0 {
			hdr["Last-Event-ID"] = strconv.Itoa(last)
		}
		res, err := s.Client.Stream(ctx, "/jobs/"+esc(jobID)+"/logs?follow=1&after="+strconv.Itoa(last), hdr)
		if err == nil {
			retries = 0
			ended, perr := readSSE(res.Body, &last, keep, w)
			res.Body.Close()
			if ended {
				return nil
			}
			err = perr
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var ae *APIError
		if errors.As(err, &ae) {
			return err
		}
		if retries++; retries > 20 {
			return fmt.Errorf("log stream lost: %v", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(min(retries, 5)) * 500 * time.Millisecond):
		}
	}
}

// readSSE prints `line` events and reports whether an `end` event arrived. last tracks the highest line number.
func readSSE(r io.Reader, last *int, keep bool, w io.Writer) (ended bool, err error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	var ev, data string
	flush := func() bool {
		defer func() { ev, data = "", "" }()
		switch ev {
		case "line":
			var l struct {
				N    int    `json:"n"`
				Text string `json:"text"`
			}
			if jsonUnmarshal(data, &l) == nil && l.N > *last {
				t := l.Text
				if !keep {
					t = StripANSI(t)
				}
				fmt.Fprintln(w, t)
				*last = l.N
			}
		case "attempt":
			*last = 0
			fmt.Fprintln(w, "--- Job restarted (new attempt) ---")
		case "end":
			return true
		}
		return false
	}
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "":
			if flush() {
				return true, nil
			}
		case strings.HasPrefix(line, "event: "):
			ev = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data += strings.TrimPrefix(line, "data: ")
		}
	}
	return false, sc.Err()
}

// RunTrigger starts a Pipeline by hand. With wait it blocks until the Run completes and exits non-zero when it fails.
func RunTrigger(ctx context.Context, hostFlag, repoSlug, pipeline, ref string, inputs []string, wait bool, w io.Writer, o output.Options) error {
	s, owner, name, err := connectRepo(hostFlag, repoSlug)
	if err != nil {
		return err
	}
	in := map[string]string{}
	for _, kv := range inputs {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			return fmt.Errorf("input %q must be written key=value", kv)
		}
		in[k] = v
	}
	var r RunInfo
	body := map[string]any{"ref": ref, "inputs": in}
	if err := s.Client.Do(ctx, "POST", "/repos/"+esc(owner)+"/"+esc(name)+"/pipelines/"+esc(pipeline)+"/runs", body, &r); err != nil {
		return err
	}
	if !wait {
		return output.Print(w, o, r, func(w io.Writer) { fmt.Fprintf(w, "Started Run #%d of %s\n", r.Number, r.Pipeline) })
	}
	fmt.Fprintf(w, "Started Run #%d of %s; waiting…\n", r.Number, r.Pipeline)
	for {
		cur, err := getRun(ctx, s, owner, name, r.Number)
		if err != nil {
			return err
		}
		if cur.Status == "completed" {
			if err := output.Print(w, o, cur, func(w io.Writer) { fmt.Fprintf(w, "Run #%d %s\n", cur.Number, cur.State()) }); err != nil {
				return err
			}
			if cur.Conclusion != "success" && cur.Conclusion != "skipped" {
				return &cliexit.Error{Code: 1}
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitPoll):
		}
	}
}

// waitPoll is how often `run trigger --wait` checks the Run (shortened in tests).
var waitPoll = 2 * time.Second

func runAction(ctx context.Context, hostFlag, repoSlug string, n int, verb string, body any, w io.Writer, o output.Options, human func(r RunInfo) string) error {
	s, owner, name, err := connectRepo(hostFlag, repoSlug)
	if err != nil {
		return err
	}
	var r RunInfo
	if err := s.Client.Do(ctx, "POST", runPath(owner, name, n, "/"+verb), body, &r); err != nil {
		return err
	}
	return output.Print(w, o, r, func(w io.Writer) { fmt.Fprintln(w, human(r)) })
}

// RunCancel cancels a Run (or rejects one that waits for approval).
func RunCancel(ctx context.Context, hostFlag, repoSlug string, n int, w io.Writer, o output.Options) error {
	return runAction(ctx, hostFlag, repoSlug, n, "cancel", nil, w, o, func(r RunInfo) string { return fmt.Sprintf("Run #%d: %s", r.Number, r.State()) })
}

// RunRerun re-runs a completed Run as a new Run (all Jobs, or only the failed ones).
func RunRerun(ctx context.Context, hostFlag, repoSlug string, n int, failedOnly bool, w io.Writer, o output.Options) error {
	return runAction(ctx, hostFlag, repoSlug, n, "rerun", map[string]bool{"failed_only": failedOnly}, w, o, func(r RunInfo) string { return fmt.Sprintf("Started Run #%d (re-run of #%d)", r.Number, n) })
}

// RunApprove approves a fork pull request Run that waits for approval.
func RunApprove(ctx context.Context, hostFlag, repoSlug string, n int, w io.Writer, o output.Options) error {
	return runAction(ctx, hostFlag, repoSlug, n, "approve", nil, w, o, func(r RunInfo) string { return fmt.Sprintf("Run #%d approved", r.Number) })
}

func jsonUnmarshal(s string, v any) error { return json.Unmarshal([]byte(s), v) }
