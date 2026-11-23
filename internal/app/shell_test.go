package app

import "testing"

func TestShellEndpoints(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	for _, v := range []struct{ name, vis string }{{"pub", "public"}, {"secret", "private"}} {
		if r := e.do("POST", "/api/v1/repos", map[string]any{"name": v.name, "visibility": v.vis}, boss, bcsrf); r.Code != 201 {
			t.Fatal(r.Code, r.Body.String())
		}
		if r := e.do("POST", "/api/v1/repos/boss/"+v.name+"/milestones", map[string]any{"title": "v1-" + v.name}, boss, bcsrf); r.Code != 201 {
			t.Fatal(r.Code, r.Body.String())
		}
	}
	if r := e.do("POST", "/api/v1/repos/boss/secret/issues", map[string]any{"title": "hidden"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}

	count := func(path, key, cookie, csrf string) int {
		r := e.do("GET", path, nil, cookie, csrf)
		if r.Code != 200 {
			t.Fatal(path, r.Code, r.Body.String())
		}
		return len(r.json()[key].([]any))
	}
	// Milestones and Explore respect Repository visibility.
	if n := count("/api/v1/search/milestones", "milestones", boss, bcsrf); n != 2 {
		t.Fatalf("owner sees %d milestones", n)
	}
	if n := count("/api/v1/search/milestones", "milestones", sarah, scsrf); n != 1 {
		t.Fatalf("outsider sees %d milestones", n)
	}
	if n := count("/api/v1/search/milestones", "milestones", "", ""); n != 1 {
		t.Fatalf("anonymous sees %d milestones", n)
	}
	if n := count("/api/v1/explore/repos", "repos", sarah, scsrf); n != 1 {
		t.Fatalf("outsider explores %d repos", n)
	}
	if n := count("/api/v1/explore/repos?q=sec", "repos", boss, bcsrf); n != 1 {
		t.Fatalf("search finds %d repos", n)
	}
	if n := count("/api/v1/explore/users", "users", "", ""); n != 2 {
		t.Fatalf("users: %d", n)
	}
	if n := count("/api/v1/explore/orgs", "orgs", "", ""); n != 0 {
		t.Fatalf("orgs: %d", n)
	}

	// The feed lists repo.created and issue.opened for the owner but never leaks private Repositories.
	if n := count("/api/v1/feed", "items", boss, bcsrf); n < 3 {
		t.Fatalf("owner feed has %d items", n)
	}
	if n := count("/api/v1/feed", "items", sarah, scsrf); n != 0 {
		t.Fatalf("outsider feed has %d items", n)
	}
	if r := e.do("GET", "/api/v1/feed", nil, "", ""); r.Code != 401 {
		t.Fatalf("anonymous feed: %d", r.Code)
	}
	if r := e.do("GET", "/api/v1/feed?context=nope", nil, boss, bcsrf); r.Code != 404 {
		t.Fatalf("unknown context: %d", r.Code)
	}
}
