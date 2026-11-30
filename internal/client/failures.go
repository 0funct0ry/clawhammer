package client

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/failures"
	"github.com/0funct0ry/clawhammer/internal/failures/render"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// RunFailures prints the failure bundle of a Run (runArg: number, "#n" or id; empty = the Repository's most
// recent Run). format is json|sarif|text; empty picks text on a terminal and json when piped.
func RunFailures(ctx context.Context, hostFlag, repoSlug, runArg, job, format string, w io.Writer, o output.Options) error {
	s, owner, name, err := connectRepo(hostFlag, repoSlug)
	if err != nil {
		return err
	}
	ref := strings.TrimPrefix(runArg, "#")
	if ref == "" {
		var l struct {
			Runs []RunInfo `json:"runs"`
		}
		if err := s.Client.Do(ctx, "GET", "/repos/"+esc(owner)+"/"+esc(name)+"/runs?limit=1", nil, &l); err != nil {
			return err
		}
		if len(l.Runs) == 0 {
			return &APIError{Status: 404, Message: "this Repository has no Runs"}
		}
		ref = strconv.Itoa(l.Runs[0].Number)
	}
	if format == "" {
		format = "json"
		if IsTerminal(w) {
			format = "text"
		}
	}
	if format != "json" && format != "sarif" && format != "text" {
		return fmt.Errorf("unknown format %q (json, sarif or text)", format)
	}
	q := url.Values{}
	if job != "" {
		q.Set("job", job)
	}
	if format == "sarif" {
		q.Set("format", "sarif")
	}
	path := "/repos/" + esc(owner) + "/" + esc(name) + "/runs/" + url.PathEscape(ref) + "/failures"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	if format == "sarif" {
		var doc any
		if err := s.Client.Do(ctx, "GET", path, nil, &doc); err != nil {
			return err
		}
		return output.Print(w, output.Options{JSON: true, JQ: o.JQ}, doc, nil)
	}
	var b failures.RunBundle
	if err := s.Client.Do(ctx, "GET", path, nil, &b); err != nil {
		return err
	}
	if format == "json" || o.JSON || o.JQ != "" {
		return output.Print(w, output.Options{JSON: true, JQ: o.JQ}, b, nil)
	}
	render.Text(w, &b, IsTerminal(w) && os.Getenv("NO_COLOR") == "")
	return nil
}
