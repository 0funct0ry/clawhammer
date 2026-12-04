package client

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// MirrorInfo mirrors a Mirror of the REST API (credentials are never returned).
type MirrorInfo struct {
	ID                  string  `json:"id"`
	Direction           string  `json:"direction"`
	URL                 string  `json:"url"`
	Enabled             bool    `json:"enabled"`
	Status              string  `json:"status"`
	Interval            int     `json:"interval"`
	LastSyncAt          *string `json:"last_sync_at"`
	ConsecutiveFailures int     `json:"consecutive_failures"`
	LastError           string  `json:"last_error"`
	PublicKey           string  `json:"public_key"`
	SSHHostKey          string  `json:"ssh_host_key"`
}

// MirrorInput carries `repo mirror add`; nil pointers are left to the server's defaults.
type MirrorInput struct {
	Direction, Provider, URL, Username, Token string
	Interval                                  *time.Duration
	SyncOnPush, Prune                         *bool
	Confirm                                   bool
}

func mirrorBase(repo string) (string, error) {
	o, n, err := SplitRepo(repo)
	if err != nil {
		return "", err
	}
	return "/repos/" + esc(o) + "/" + esc(n) + "/mirrors", nil
}

func printMirror(w io.Writer, m MirrorInfo) {
	fmt.Fprintf(w, "%s  %s  %s  %s\n", m.ID, m.Direction, m.Status, m.URL)
	if m.PublicKey != "" {
		fmt.Fprintf(w, "Add this deploy key (with write access) to the remote:\n%s\n", m.PublicKey)
	}
}

// MirrorAdd creates a Mirror and prints it; a push Mirror over SSH prints its public key.
func MirrorAdd(ctx context.Context, hostFlag, repo string, in MirrorInput, w io.Writer, o output.Options) error {
	base, err := mirrorBase(repo)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	body := map[string]any{"direction": in.Direction, "provider": in.Provider, "url": in.URL, "username": in.Username, "token": in.Token, "confirm": in.Confirm}
	if in.Interval != nil {
		body["interval"] = int(in.Interval.Seconds())
	}
	if in.SyncOnPush != nil {
		body["sync_on_push"] = *in.SyncOnPush
	}
	if in.Prune != nil {
		body["prune"] = *in.Prune
	}
	var m MirrorInfo
	if err := s.Client.Do(ctx, "POST", base, body, &m); err != nil {
		return err
	}
	return output.Print(w, o, m, func(w io.Writer) { printMirror(w, m) })
}

// MirrorList lists a Repository's Mirrors.
func MirrorList(ctx context.Context, hostFlag, repo string, w io.Writer, o output.Options) error {
	base, err := mirrorBase(repo)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var out struct {
		Items []MirrorInfo `json:"items"`
	}
	if err := s.Client.Do(ctx, "GET", base, nil, &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) {
		rows := make([][]string, 0, len(out.Items))
		for _, m := range out.Items {
			last := "never"
			if m.LastSyncAt != nil {
				last = *m.LastSyncAt
			}
			rows = append(rows, []string{m.ID, m.Direction, m.Status, last, m.URL})
		}
		output.Table(w, []string{"ID", "DIRECTION", "STATUS", "LAST SYNC", "URL"}, rows)
	})
}

// MirrorAction runs sync, convert, retrust or remove on one Mirror.
func MirrorAction(ctx context.Context, hostFlag, repo, id, action string, w io.Writer) error {
	base, err := mirrorBase(repo)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	method, path, done := "POST", base+"/"+esc(id)+"/"+action, ""
	switch action {
	case "sync":
		done = "Sync of Mirror %s requested\n"
	case "convert":
		done = "Mirror %s converted: %s is a regular Repository now\n"
	case "retrust":
		done = "Mirror %s will trust the SSH host key it sees next\n"
	case "remove":
		method, path, done = "DELETE", base+"/"+esc(id), "Mirror %s removed\n"
	default:
		return fmt.Errorf("unknown Mirror action %q", action)
	}
	if err := s.Client.Do(ctx, method, path, nil, nil); err != nil {
		return err
	}
	if action == "convert" {
		_, err = fmt.Fprintf(w, done, id, repo)
		return err
	}
	_, err = fmt.Fprintf(w, done, id)
	return err
}
