package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// ReleaseAsset is one downloadable file of a Release as the API reports it.
type ReleaseAsset struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	Downloads int64  `json:"downloads"`
	Generated bool   `json:"generated"`
	URL       string `json:"url"`
}

// ReleaseInfo is the subset of the Release JSON the CLI prints.
type ReleaseInfo struct {
	Tag         string         `json:"tag"`
	Title       string         `json:"title"`
	Notes       string         `json:"notes"`
	TargetRef   string         `json:"target_ref"`
	TargetSHA   string         `json:"target_sha"`
	Draft       bool           `json:"draft"`
	Prerelease  bool           `json:"prerelease"`
	Latest      bool           `json:"latest"`
	PublishedAt *time.Time     `json:"published_at"`
	HTMLURL     string         `json:"html_url"`
	Assets      []ReleaseAsset `json:"assets"`
}

func (r ReleaseInfo) state() string {
	switch {
	case r.Draft:
		return "draft"
	case r.Prerelease:
		return "pre-release"
	case r.Latest:
		return "latest"
	}
	return "published"
}

func releasesPath(owner, name string) string {
	return "/repos/" + esc(owner) + "/" + esc(name) + "/releases"
}

func fetchRelease(ctx context.Context, s *Session, owner, name, tag string) (*ReleaseInfo, json.RawMessage, error) {
	p := releasesPath(owner, name) + "/latest"
	if tag != "" && tag != "latest" {
		p = releasesPath(owner, name) + "/" + esc(tag)
	}
	var raw json.RawMessage
	if err := s.Client.Do(ctx, "GET", p, nil, &raw); err != nil {
		return nil, nil, err
	}
	var r ReleaseInfo
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, nil, err
	}
	return &r, raw, nil
}

// ReleaseList lists the Releases of a Repository, newest first (drafts first for writers).
func ReleaseList(ctx context.Context, hostFlag, repo string, limit int, w io.Writer, o output.Options) error {
	s, owner, name, err := connectRepo(hostFlag, repo)
	if err != nil {
		return err
	}
	var out struct {
		Items []json.RawMessage `json:"items"`
	}
	p := releasesPath(owner, name) + "?limit=" + strconv.Itoa(limit)
	if err := s.Client.Do(ctx, "GET", p, nil, &out); err != nil {
		return err
	}
	rows := make([]ReleaseInfo, 0, len(out.Items))
	for _, raw := range out.Items {
		var r ReleaseInfo
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		rows = append(rows, r)
	}
	return output.Print(w, o, out, func(w io.Writer) {
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "TAG\tSTATE\tTITLE\tASSETS\tPUBLISHED")
		for _, r := range rows {
			when := "-"
			if r.PublishedAt != nil {
				when = r.PublishedAt.Format("2006-01-02")
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\n", r.Tag, r.state(), r.Title, len(r.Assets), when)
		}
		_ = tw.Flush()
	})
}

// ReleaseView prints one Release; an empty tag (or "latest") shows the Latest one.
func ReleaseView(ctx context.Context, hostFlag, repo, tag string, w io.Writer, o output.Options) error {
	s, owner, name, err := connectRepo(hostFlag, repo)
	if err != nil {
		return err
	}
	r, raw, err := fetchRelease(ctx, s, owner, name, tag)
	if err != nil {
		return err
	}
	return output.Print(w, o, raw, func(w io.Writer) {
		fmt.Fprintf(w, "%s  [%s]\n", r.Tag, r.state())
		if r.Title != "" {
			fmt.Fprintf(w, "title:   %s\n", r.Title)
		}
		fmt.Fprintf(w, "target:  %s (%.12s)\nurl:     %s\n", r.TargetRef, r.TargetSHA, r.HTMLURL)
		if r.Notes != "" {
			fmt.Fprintf(w, "\n%s\n", strings.TrimSpace(r.Notes))
		}
		if len(r.Assets) > 0 {
			fmt.Fprintln(w, "\nassets:")
			for _, a := range r.Assets {
				fmt.Fprintf(w, "  %-40s %10d  %.12s\n", a.Name, a.Size, a.SHA256)
			}
		}
	})
}

// ReleaseCreateOpts are the inputs of `release create`.
type ReleaseCreateOpts struct {
	Repo, Tag, Target, Title, Notes string
	Generate, Draft, Prerelease     bool
	Latest                          bool
	Files                           []string
}

// ReleaseCreate creates a Release. With files and no --draft it creates a draft, uploads the
// files, then publishes, so a published Release never appears without its assets.
func ReleaseCreate(ctx context.Context, hostFlag string, o ReleaseCreateOpts, w, progress io.Writer) error {
	s, owner, name, err := connectRepo(hostFlag, o.Repo)
	if err != nil {
		return err
	}
	for _, f := range o.Files {
		if st, err := os.Stat(f); err != nil || st.IsDir() {
			return fmt.Errorf("cannot read %s", f)
		}
	}
	draft := o.Draft || len(o.Files) > 0
	body := map[string]any{"tag_name": o.Tag, "target": o.Target, "title": o.Title, "notes": o.Notes,
		"draft": draft, "prerelease": o.Prerelease, "generate_notes": o.Generate}
	if o.Latest {
		body["make_latest"] = "pin"
	}
	var made ReleaseInfo
	if err := s.Client.Do(ctx, "POST", releasesPath(owner, name), body, &made); err != nil {
		return err
	}
	if len(o.Files) > 0 {
		if err := uploadFiles(ctx, s, owner, name, made.Tag, o.Files, false, progress); err != nil {
			return fmt.Errorf("%w (the Release %s was left as a draft)", err, made.Tag)
		}
		if !o.Draft {
			if err := s.Client.Do(ctx, "PATCH", releasesPath(owner, name)+"/"+esc(made.Tag), map[string]any{"draft": false}, &made); err != nil {
				return err
			}
		}
	}
	_, err = fmt.Fprintf(w, "%s (%s) %s\n", made.Tag, made.state(), made.HTMLURL)
	return err
}

// ReleaseEditOpts are the inputs of `release edit`; nil fields stay unchanged.
type ReleaseEditOpts struct {
	Repo, Tag            string
	Target, Title, Notes *string
	Draft, Prerelease    *bool
	Latest               *bool
	Generate             bool
}

// ReleaseEdit updates a Release; --draft=false publishes it.
func ReleaseEdit(ctx context.Context, hostFlag string, o ReleaseEditOpts, w io.Writer) error {
	s, owner, name, err := connectRepo(hostFlag, o.Repo)
	if err != nil {
		return err
	}
	body := map[string]any{}
	set := func(k string, v any, ok bool) {
		if ok {
			body[k] = v
		}
	}
	set("target", o.Target, o.Target != nil)
	set("title", o.Title, o.Title != nil)
	set("notes", o.Notes, o.Notes != nil)
	set("draft", o.Draft, o.Draft != nil)
	set("prerelease", o.Prerelease, o.Prerelease != nil)
	if o.Latest != nil {
		mode := "auto"
		if *o.Latest {
			mode = "pin"
		}
		body["make_latest"] = mode
	}
	if o.Generate {
		var g struct{ Body, Title string }
		gen := map[string]any{"tag_name": o.Tag}
		if o.Target != nil {
			gen["target"] = *o.Target
		}
		if err := s.Client.Do(ctx, "POST", releasesPath(owner, name)+"/generate-notes", gen, &g); err != nil {
			return err
		}
		body["notes"] = g.Body
	}
	if len(body) == 0 {
		return fmt.Errorf("nothing to change: pass at least one flag")
	}
	var r ReleaseInfo
	if err := s.Client.Do(ctx, "PATCH", releasesPath(owner, name)+"/"+esc(o.Tag), body, &r); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s (%s) %s\n", r.Tag, r.state(), r.HTMLURL)
	return err
}

// ReleaseDelete deletes a Release, and with cleanupTag its tag too.
func ReleaseDelete(ctx context.Context, hostFlag, repo, tag string, cleanupTag bool, w io.Writer) error {
	s, owner, name, err := connectRepo(hostFlag, repo)
	if err != nil {
		return err
	}
	p := releasesPath(owner, name) + "/" + esc(tag)
	if cleanupTag {
		p += "?delete_tag=true"
	}
	if err := s.Client.Do(ctx, "DELETE", p, nil, nil); err != nil {
		return err
	}
	msg := "deleted Release " + tag
	if cleanupTag {
		msg += " and its tag"
	}
	_, err = fmt.Fprintln(w, msg)
	return err
}
