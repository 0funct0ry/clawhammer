package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/output"
)

func issueBase(repoSlug, number string) (string, int, error) {
	if repoSlug == "" {
		return "", 0, fmt.Errorf("--repo is required")
	}
	o, n, err := splitRepo(repoSlug)
	if err != nil {
		return "", 0, err
	}
	num, err := strconv.Atoi(strings.TrimPrefix(number, "#"))
	if err != nil || num < 1 {
		return "", 0, fmt.Errorf("the Issue is a number such as 42 or #42")
	}
	return "/repos/" + esc(o) + "/" + esc(n) + "/issues/" + strconv.Itoa(num), num, nil
}

func readInput(file string, stdin io.Reader) ([]byte, error) {
	if file == "" || file == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(file)
}

func planLine(w io.Writer, verb string, p *domain.Plan, issue int) {
	fmt.Fprintf(w, "%s Plan r%d on #%d (%s, %d files): %s\n", verb, p.Revision, issue, strings.ReplaceAll(p.Status, "_", " "), len(p.Doc.Files), p.Doc.Summary)
}

// PlanSubmit proposes a Plan document (JSON, from a file or stdin) on an Issue.
func PlanSubmit(ctx context.Context, hostFlag, repoSlug, issue, file string, stdin io.Reader, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	p, n, err := issueBase(repoSlug, issue)
	if err != nil {
		return err
	}
	raw, err := readInput(file, stdin)
	if err != nil {
		return err
	}
	var doc domain.PlanDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("the Plan is not valid JSON: %w", err)
	}
	var pl domain.Plan
	if err := s.Client.Do(ctx, "POST", p+"/plans", doc, &pl); err != nil {
		return err
	}
	return output.Print(w, o, pl, func(w io.Writer) { planLine(w, "proposed", &pl, n) })
}

// PlanView shows the latest revision of the Plan on an Issue and the decision history.
func PlanView(ctx context.Context, hostFlag, repoSlug, issue string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	p, n, err := issueBase(repoSlug, issue)
	if err != nil {
		return err
	}
	var ps []*domain.Plan
	if err := s.Client.Do(ctx, "GET", p+"/plans", nil, &ps); err != nil {
		return err
	}
	return output.Print(w, o, ps, func(w io.Writer) {
		if len(ps) == 0 {
			fmt.Fprintf(w, "no Plan on #%d\n", n)
			return
		}
		for _, pl := range ps {
			planLine(w, "", pl, n)
			if pl.DecisionNote != "" {
				fmt.Fprintf(w, "  note by @%s: %s\n", pl.DecidedBy, pl.DecisionNote)
			}
		}
		last := ps[len(ps)-1]
		fmt.Fprintf(w, "approach: %s\n", last.Doc.Approach)
		for _, f := range last.Doc.Files {
			fmt.Fprintf(w, "  %-7s %s  %s\n", f.Change, f.Path, f.Reason)
		}
	})
}

// PlanDecide approves, requests changes on, or rejects the latest Plan revision.
func PlanDecide(ctx context.Context, hostFlag, repoSlug, issue, decision, note string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	p, n, err := issueBase(repoSlug, issue)
	if err != nil {
		return err
	}
	var pl domain.Plan
	if err := s.Client.Do(ctx, "POST", p+"/plans/decision", map[string]any{"decision": decision, "note": note}, &pl); err != nil {
		return err
	}
	return output.Print(w, o, pl, func(w io.Writer) { planLine(w, "decided:", &pl, n) })
}

// TrajectoryUpload uploads a JSONL Trajectory (file or stdin) and attaches it to a PR or Run.
func TrajectoryUpload(ctx context.Context, hostFlag, repoSlug string, pr, run int, file string, stdin io.Reader, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if repoSlug == "" {
		return fmt.Errorf("--repo is required")
	}
	if (pr > 0) == (run > 0) {
		return fmt.Errorf("give exactly one of --pr or --run")
	}
	ow, nm, err := splitRepo(repoSlug)
	if err != nil {
		return err
	}
	raw, err := readInput(file, stdin)
	if err != nil {
		return err
	}
	path := "/repos/" + esc(ow) + "/" + esc(nm) + "/pulls/" + strconv.Itoa(pr) + "/trajectory"
	if run > 0 {
		path = "/repos/" + esc(ow) + "/" + esc(nm) + "/runs/" + strconv.Itoa(run) + "/trajectory"
	}
	req, err := http.NewRequestWithContext(ctx, "PUT", s.Client.Base+"/api/v1"+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-ndjson")
	req.Header.Set("Accept", "application/json")
	if s.Client.Token != "" {
		req.Header.Set("Authorization", "Bearer "+s.Client.Token)
	}
	res, err := s.Client.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach %s: %w", s.Client.Base, err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return s.Client.apiError(res)
	}
	var tr domain.Trajectory
	if err := json.NewDecoder(res.Body).Decode(&tr); err != nil {
		return err
	}
	return output.Print(w, o, tr, func(w io.Writer) {
		fmt.Fprintf(w, "attached Trajectory by @%s: %d steps, %d commands, %d test iterations\n", tr.Agent, tr.Summary.Steps, tr.Summary.Commands, tr.Summary.TestIterations)
	})
}
