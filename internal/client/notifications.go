package client

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// NotificationInfo mirrors one inbox row of the REST API.
type NotificationInfo struct {
	ID         string `json:"id"`
	Repo       string `json:"repo"`
	SubjectRef string `json:"subject_ref"`
	Reason     string `json:"reason"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	State      string `json:"state"`
	Pinned     bool   `json:"pinned"`
	UpdatedAt  string `json:"updated_at"`
}

// NotificationList prints the inbox filtered by state, reason and Repository.
func NotificationList(ctx context.Context, hostFlag, state, reason, repo string, limit int, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	q := url.Values{}
	if state != "" {
		q.Set("state", state)
	}
	if reason != "" {
		q.Set("reason", reason)
	}
	if repo != "" {
		q.Set("repo", repo)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out struct {
		Items      []NotificationInfo `json:"items"`
		NextCursor string             `json:"next_cursor"`
	}
	if err := s.Client.Do(ctx, "GET", "/user/notifications?"+q.Encode(), nil, &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) {
		rows := make([][]string, 0, len(out.Items))
		for _, n := range out.Items {
			rows = append(rows, []string{n.ID, n.State, n.Reason, n.SubjectRef, n.Title})
		}
		output.Table(w, []string{"ID", "STATE", "REASON", "SUBJECT", "TITLE"}, rows)
	})
}

// NotificationCount prints the unread count.
func NotificationCount(ctx context.Context, hostFlag string, w io.Writer, o output.Options) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var out struct {
		Unread int `json:"unread"`
	}
	if err := s.Client.Do(ctx, "GET", "/user/notifications/count", nil, &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) { fmt.Fprintln(w, out.Unread) })
}

// NotificationMark moves one notification (id) or every matching one (all) to state read or done.
func NotificationMark(ctx context.Context, hostFlag, id string, all bool, repo, state string, w io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if all {
		q := url.Values{}
		if repo != "" {
			q.Set("repo", repo)
		}
		var out struct {
			Updated int `json:"updated"`
		}
		if err := s.Client.Do(ctx, "PUT", "/user/notifications?"+q.Encode(), map[string]string{"state": state}, &out); err != nil {
			return err
		}
		fmt.Fprintf(w, "%d notifications marked %s\n", out.Updated, state)
		return nil
	}
	if err := s.Client.Do(ctx, "PATCH", "/user/notifications/"+esc(id), map[string]string{"state": state}, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "marked %s\n", state)
	return nil
}
