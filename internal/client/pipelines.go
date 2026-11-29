package client

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// PipelineSummary is one row of `pipeline list`.
type PipelineSummary struct {
	Stem      string   `json:"stem"`
	Name      string   `json:"name"`
	Path      string   `json:"path"`
	Format    string   `json:"format"`
	Triggers  []string `json:"triggers"`
	JobCount  int      `json:"job_count"`
	Valid     bool     `json:"valid"`
	LastError string   `json:"last_error"`
}

// PipelineList lists a Repository's Pipelines from the server.
func PipelineList(ctx context.Context, hostFlag, repoSlug, ref string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	owner, name, err := SplitRepo(repoSlug)
	if err != nil {
		return err
	}
	path := "/repos/" + esc(owner) + "/" + esc(name) + "/pipelines"
	if ref != "" {
		path += "?ref=" + esc(ref)
	}
	var out struct {
		Pipelines []PipelineSummary `json:"pipelines"`
	}
	if err := s.Client.Do(ctx, "GET", path, nil, &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) {
		rows := make([][]string, 0, len(out.Pipelines))
		for _, p := range out.Pipelines {
			status := "valid"
			if !p.Valid {
				status = "invalid: " + p.LastError
			}
			rows = append(rows, []string{p.Stem, p.Name, p.Format, status, strings.Join(p.Triggers, ","), fmt.Sprint(p.JobCount)})
		}
		output.Table(w, []string{"STEM", "NAME", "FORMAT", "STATUS", "TRIGGERS", "JOBS"}, rows)
	})
}
