package client

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// RunnerInfo is one Runner as the server lists it.
type RunnerInfo struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`
	Scope       string     `json:"scope"`
	Inherited   bool       `json:"inherited"`
	Status      string     `json:"status"`
	Labels      []string   `json:"labels"`
	Version     string     `json:"version"`
	LastSeenAt  *time.Time `json:"last_seen_at"`
	Concurrency int        `json:"max_concurrency"`
}

// RunnerList lists Runners at a scope: -R owner/name (with inherited ones), -o owner (Organization or
// your own account), or the whole site when neither is given (site admins).
func RunnerList(ctx context.Context, hostFlag string, sc CIScope, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	path := "/runners"
	if sc.Repo != "" || sc.Owner != "" {
		p, err := sc.path(ctx, s)
		if err != nil {
			return err
		}
		path = p + "/runners"
	}
	var out struct {
		Runners []RunnerInfo `json:"runners"`
	}
	if err := s.Client.Do(ctx, "GET", path, nil, &out); err != nil {
		return err
	}
	return output.Print(w, o, out.Runners, func(w io.Writer) {
		if len(out.Runners) == 0 {
			fmt.Fprintln(w, "No Runners")
			return
		}
		for _, r := range out.Runners {
			seen := "never"
			if r.LastSeenAt != nil {
				seen = r.LastSeenAt.Format("2006-01-02 15:04:05")
			}
			scope := r.Scope
			if r.Inherited {
				scope += " (inherited)"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t[%s]\t%s\tseen %s\n", r.ID, r.Name, scope, r.Status, strings.Join(r.Labels, ","), r.Version, seen)
		}
	})
}

// RunnerRemove removes a Runner; its token stops working at once and its Jobs are requeued.
func RunnerRemove(ctx context.Context, hostFlag, id string, w io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "DELETE", "/runners/"+url.PathEscape(id), nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "Runner %s removed\n", id)
	return nil
}
