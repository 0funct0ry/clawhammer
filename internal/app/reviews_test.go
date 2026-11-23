package app

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCodeReview(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	mira, mcsrf := e.signInAs(boss, bcsrf, "mira")
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api", "visibility": "public"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	base := "/api/v1/repos/boss/atlas-api"
	rw := e.newPAT(boss, bcsrf, "rw", "repo:read", "repo:write")
	u, _ := url.Parse(srv.URL + "/boss/atlas-api.git")
	u.User = url.UserPassword("boss", rw)
	work := t.TempDir()
	put := func(name, content string) {
		if err := os.WriteFile(filepath.Join(work, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustGit(t, work, "init", "-q", "-b", "main")
	put("CODEOWNERS", "*.txt @mira\n")
	put("a.txt", "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\n")
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "init")
	mustGit(t, work, "push", "-q", u.String(), "main")
	mustGit(t, work, "checkout", "-q", "-b", "feat")
	put("a.txt", "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\n")
	put("b.go", "package b\n")
	mustGit(t, work, "add", ".")
	mustGit(t, work, "commit", "-q", "-m", "more lines")
	mustGit(t, work, "push", "-q", u.String(), "feat")

	if r := e.do("POST", base+"/pulls", map[string]any{"head": "feat", "title": "More lines"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	rv := base + "/pulls/1"
	get := func() map[string]any {
		r := e.do("GET", rv+"/reviews", nil, boss, "")
		if r.Code != 200 {
			t.Fatal(r.Code, r.Body.String())
		}
		return r.json()
	}
	// CODEOWNERS requests @mira (a.txt matches *.txt, b.go has no owner).
	o := get()
	rqs := o["requests"].([]any)
	if len(rqs) != 1 || rqs[0].(map[string]any)["reviewer"].(map[string]any)["slug"] != "mira" || rqs[0].(map[string]any)["source"] != "codeowners" {
		t.Fatalf("requests: %v", rqs)
	}
	if owned := o["owners"].([]any); len(owned) != 1 || owned[0].(map[string]any)["path"] != "a.txt" {
		t.Fatalf("owners: %v", owned)
	}
	if pr := e.do("GET", base+"/pulls/1", nil, boss, "").json()["pull"].(map[string]any); pr["review_decision"] != "review_requested" {
		t.Fatalf("decision: %v", pr["review_decision"])
	}

	// mira buffers three comments in a pending review: two suggestions and a plain note.
	comment := func(line int, body string) string {
		r := e.do("POST", rv+"/review-comments", map[string]any{"path": "a.txt", "line": line, "body": body}, mira, mcsrf)
		if r.Code != 201 {
			t.Fatal(line, r.Code, r.Body.String())
		}
		return r.json()["id"].(string)
	}
	s1 := comment(2, "Make it louder\n```suggestion\nTWO\nTWO-B\n```")
	s2 := comment(5, "```suggestion\nFIVE\n```")
	note := comment(8, "why eight?")
	if r := e.do("GET", rv+"/reviews", nil, boss, ""); len(r.json()["comments"].([]any)) != 0 {
		t.Fatal("pending comments must be private")
	}
	if r := e.do("POST", rv+"/review-comments", map[string]any{"path": "a.txt", "line": 99, "body": "x"}, mira, mcsrf); r.Code != 422 {
		t.Fatalf("line outside the file: %d", r.Code)
	}
	// Someone else's pending suggestion does not exist for the author.
	if r := e.do("POST", rv+"/suggestions/apply", map[string]any{"comments": []string{s1}}, boss, bcsrf); r.Code != 404 {
		t.Fatalf("pending apply: %d %s", r.Code, r.Body.String())
	}
	// The author cannot approve their own PR; mira submits her comments as a review.
	if r := e.do("POST", rv+"/reviews", map[string]any{"state": "approved"}, boss, bcsrf); r.Code != 403 {
		t.Fatalf("self approval: %d", r.Code)
	}
	if r := e.do("POST", rv+"/reviews", map[string]any{"state": "commented", "body": "A few thoughts"}, mira, mcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	o = get()
	if len(o["comments"].([]any)) != 3 || len(o["requests"].([]any)) != 0 {
		t.Fatalf("after submit: %v", o)
	}

	// Reply and resolve a thread.
	r := e.do("POST", rv+"/review-comments", map[string]any{"reply_to": note, "body": "because"}, boss, bcsrf)
	if r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("PUT", rv+"/review-comments/"+note+"/resolve", map[string]any{"resolved": true}, boss, bcsrf); r.Code != 204 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("PUT", rv+"/review-comments/"+note+"/resolve", map[string]any{"resolved": false}, boss, bcsrf); r.Code != 204 {
		t.Fatal(r.Code)
	}

	// Batch-apply both suggestions into one commit with a Co-authored-by trailer.
	r = e.do("POST", rv+"/suggestions/apply", map[string]any{"comments": []string{s1, s2}}, boss, bcsrf)
	if r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	mustGit(t, work, "fetch", "-q", u.String(), "feat:fetched")
	if n := strings.TrimSpace(mustGit(t, work, "rev-list", "--count", "main..fetched")); n != "2" {
		t.Fatalf("one commit on top of the original: %s", n)
	}
	if msg := mustGit(t, work, "log", "-1", "--format=%B", "fetched"); !strings.Contains(msg, "Apply 2 suggestions") || !strings.Contains(msg, "Co-authored-by: mira <mira@x.io>") {
		t.Fatalf("commit message: %q", msg)
	}
	if got := mustGit(t, work, "show", "fetched:a.txt"); got != "one\nTWO\nTWO-B\nthree\nfour\nFIVE\nsix\nseven\neight\nnine\n" {
		t.Fatalf("a.txt: %q", got)
	}
	// Applied suggestions cannot be applied again; the plain note followed the shifted lines.
	if r := e.do("POST", rv+"/suggestions/apply", map[string]any{"comments": []string{s1}}, boss, bcsrf); r.Code != 409 {
		t.Fatalf("re-apply: %d", r.Code)
	}
	for _, c := range get()["comments"].([]any) {
		m := c.(map[string]any)
		if m["id"] == note && (m["line"].(float64) != 9 || m["outdated"] == true) {
			t.Fatalf("note should move to line 9: %v", m)
		}
		if m["id"] == s1 && m["applied"] != true {
			t.Fatalf("s1 applied: %v", m)
		}
	}

	// A push that edits the note's line makes it outdated.
	mustGit(t, work, "checkout", "-q", "-f", "fetched")
	put("a.txt", "one\nTWO\nTWO-B\nthree\nfour\nFIVE\nsix\nseven\nEIGHT\nnine\n")
	mustGit(t, work, "commit", "-q", "-am", "shout eight")
	mustGit(t, work, "push", "-q", u.String(), "HEAD:feat")
	found := false
	for _, c := range get()["comments"].([]any) {
		if m := c.(map[string]any); m["id"] == note {
			found = true
			if m["outdated"] != true {
				t.Fatalf("note should be outdated: %v", m)
			}
		}
	}
	if !found {
		t.Fatal("note missing")
	}

	// Approve, then dismiss.
	r = e.do("POST", rv+"/reviews", map[string]any{"state": "approved", "body": "lgtm"}, mira, mcsrf)
	if r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	id := r.json()["id"].(string)
	if pr := e.do("GET", base+"/pulls/1", nil, boss, "").json()["pull"].(map[string]any); pr["review_decision"] != "approved" {
		t.Fatalf("decision: %v", pr["review_decision"])
	}
	if r := e.do("POST", rv+"/reviews/"+id+"/dismiss", map[string]any{"reason": "stale"}, mira, mcsrf); r.Code != 403 {
		t.Fatalf("a reader cannot dismiss: %d", r.Code)
	}
	if r := e.do("POST", rv+"/reviews/"+id+"/dismiss", map[string]any{"reason": "stale"}, boss, bcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if d := get()["decision"]; d == "approved" {
		t.Fatal(fmt.Sprint("dismissed approval still counts: ", d))
	}
	// Re-request review.
	if r := e.do("POST", rv+"/reviewers", map[string]any{"reviewers": []string{"mira"}}, boss, bcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
}
