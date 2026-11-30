package client

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"
)

// TailEvents follows GET /events and prints each Event as a text line or, with asJSON, one envelope per line.
// A dropped connection resumes with Last-Event-ID; `reset` frames are reported on stderr-style lines.
func TailEvents(ctx context.Context, hostFlag, repoSlug, types string, asJSON bool, w io.Writer) error {
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	q := url.Values{}
	if repoSlug != "" {
		if _, _, err := SplitRepo(repoSlug); err != nil {
			return err
		}
		q.Set("repo", repoSlug)
	}
	if types != "" {
		q.Set("types", types)
	}
	last, retries := "", 0
	for {
		hdr := map[string]string{"Accept": "text/event-stream"}
		if last != "" {
			hdr["Last-Event-ID"] = last
		}
		path := "/events"
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
		res, err := s.Client.Stream(ctx, path, hdr)
		if err == nil {
			retries = 0
			err = readEventFrames(res.Body, &last, asJSON, w)
			res.Body.Close()
		}
		if ctx.Err() != nil {
			return nil
		}
		var ae *APIError
		if errors.As(err, &ae) {
			return err
		}
		if retries++; retries > 20 {
			return fmt.Errorf("event stream lost: %v", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Duration(min(retries, 5)) * time.Second):
		}
	}
}

func readEventFrames(r io.Reader, last *string, asJSON bool, w io.Writer) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	var id, ev, data string
	for sc.Scan() {
		ln := sc.Text()
		switch {
		case ln == "":
			if ev != "" && data != "" {
				if ev == "reset" {
					fmt.Fprintf(w, "# reset %s\n", data)
				} else {
					printEvent(w, ev, data, asJSON)
					if id != "" {
						*last = id
					}
				}
			}
			id, ev, data = "", "", ""
		case strings.HasPrefix(ln, "id: "):
			id = ln[4:]
		case strings.HasPrefix(ln, "event: "):
			ev = ln[7:]
		case strings.HasPrefix(ln, "data: "):
			data += ln[6:]
		}
	}
	return sc.Err()
}

func printEvent(w io.Writer, ev, data string, asJSON bool) {
	if asJSON {
		fmt.Fprintln(w, data)
		return
	}
	var env struct {
		At    time.Time `json:"at"`
		Repo  string    `json:"repo"`
		Actor struct{ Slug string }
		URL   string `json:"url"`
	}
	_ = json.Unmarshal([]byte(data), &env)
	fmt.Fprintf(w, "%s  %-24s %-24s %s  %s\n", env.At.Local().Format("15:04:05"), ev, env.Repo, env.Actor.Slug, env.URL)
}
