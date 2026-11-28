package app

import "testing"

func TestForkAndCrossRepoPull(t *testing.T) {
	for _, strategy := range []string{"merge", "squash", "rebase", "ff"} {
		t.Run(strategy, func(t *testing.T) {
			e := newEnv(t, "invite")
			boss, bcsrf := e.setup()
			sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
			tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
			e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas", "visibility": "public", "readme": true}, sarah, scsrf)

			w := e.do("POST", "/api/v1/repos/sarah/atlas/fork", nil, tom, tcsrf)
			if w.Code != 201 {
				t.Fatal(w.Code, w.Body.String())
			}
			if ff := w.json()["forked_from"].(map[string]any); ff["owner"] != "sarah" || ff["name"] != "atlas" {
				t.Fatal(w.Body.String())
			}
			if w := e.do("POST", "/api/v1/repos/sarah/atlas/fork", nil, tom, tcsrf); w.Code != 409 {
				t.Fatal("second fork must conflict", w.Code)
			}
			if w := e.do("GET", "/api/v1/repos/sarah/atlas/forks", nil, tom, ""); len(w.json()["forks"].([]any)) != 1 {
				t.Fatal(w.Body.String())
			}
			// Edit README in the fork's browser editor on a new branch, then open a PR to the parent.
			g := e.do("GET", "/api/v1/repos/tom/atlas/contents/README.md", nil, tom, "").json()["sha"].(string)
			if w := e.do("PUT", "/api/v1/repos/tom/atlas/contents/README.md", map[string]any{"message": "Improve README", "content": b64("# better\n"), "sha": g, "new_branch": "tom-patch-1"}, tom, tcsrf); w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			w = e.do("POST", "/api/v1/repos/sarah/atlas/pulls", map[string]any{"title": "Better README", "head": "tom-patch-1", "head_repo": "tom/atlas", "base": "main"}, tom, tcsrf)
			if w.Code != 201 {
				t.Fatal(w.Code, w.Body.String())
			}
			n := "1"
			e.dep.Pulls.Wait()
			if w := e.do("POST", "/api/v1/repos/sarah/atlas/pulls/"+n+"/merge", map[string]any{"strategy": strategy}, sarah, scsrf); w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			if w := e.do("GET", "/api/v1/repos/sarah/atlas/contents/README.md", nil, sarah, ""); w.json()["content"] != "# better\n" {
				t.Fatal("parent must have the fork's change", w.Body.String())
			}
		})
	}
}

func TestForkPrivateAndUnrelated(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	e.do("POST", "/api/v1/repos", map[string]any{"name": "secret", "readme": true}, sarah, scsrf)
	if w := e.do("POST", "/api/v1/repos/sarah/secret/fork", nil, tom, tcsrf); w.Code != 404 {
		t.Fatal("no read, no fork", w.Code)
	}
	e.do("POST", "/api/v1/repos", map[string]any{"name": "other", "readme": true}, tom, tcsrf)
	e.do("POST", "/api/v1/repos", map[string]any{"name": "pub", "visibility": "public", "readme": true}, sarah, scsrf)
	f := e.do("POST", "/api/v1/repos/sarah/pub/fork", map[string]any{"name": "pub-fork"}, tom, tcsrf)
	if f.Code != 201 || f.json()["repo"].(map[string]any)["visibility"] != "public" {
		t.Fatal(f.Code, f.Body.String())
	}
	if w := e.do("POST", "/api/v1/repos/sarah/pub/pulls", map[string]any{"title": "x", "head": "main", "head_repo": "tom/other", "base": "main"}, tom, tcsrf); w.Code != 422 && w.Code != 404 {
		t.Fatal("unrelated head repo must be refused", w.Code, w.Body.String())
	}
}

func TestCrossRepoPullHeadDeleted(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas", "visibility": "public", "readme": true}, sarah, scsrf)
	e.do("POST", "/api/v1/repos/sarah/atlas/fork", nil, tom, tcsrf)
	g := e.do("GET", "/api/v1/repos/tom/atlas/contents/README.md", nil, tom, "").json()["sha"].(string)
	e.do("PUT", "/api/v1/repos/tom/atlas/contents/README.md", map[string]any{"message": "m", "content": b64("x\n"), "sha": g, "new_branch": "p"}, tom, tcsrf)
	e.do("POST", "/api/v1/repos/sarah/atlas/pulls", map[string]any{"title": "T", "head": "p", "head_repo": "tom/atlas", "base": "main"}, tom, tcsrf)
	e.do("DELETE", "/api/v1/repos/tom/atlas", nil, tom, tcsrf)
	if w := e.do("POST", "/api/v1/repos/sarah/atlas/pulls/1/merge", map[string]any{"strategy": "squash"}, sarah, scsrf); w.Code != 409 {
		t.Fatal("deleted head repo must block the merge", w.Code, w.Body.String())
	}
}
