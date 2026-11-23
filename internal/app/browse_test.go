package app

import (
	"strings"
	"testing"
)

func TestBrowseAPI(t *testing.T) {
	e := newEnv(t, "invite")
	cookie, csrf := e.setup()
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas-api", "visibility": "private", "readme": true, "license": "mit", "gitignore": "go"}, cookie, csrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	base := "/api/v1/repos/boss/atlas-api"

	r := e.do("GET", base+"/tree/", nil, cookie, "")
	if r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	doc := r.json()
	if doc["ref"] != "main" || doc["readme"] == nil {
		t.Fatalf("tree doc: %v", doc)
	}
	names := map[string]bool{}
	for _, x := range doc["entries"].([]any) {
		m := x.(map[string]any)
		names[m["name"].(string)] = true
		if m["commit"] == nil {
			t.Fatalf("entry without last commit: %v", m)
		}
	}
	if !names["README.md"] || !names["LICENSE"] {
		t.Fatalf("entries %v", names)
	}
	// ETag round trip
	etag := r.Header().Get("ETag")
	if etag == "" || r.Header().Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("headers %v", r.Header())
	}
	if w := e.req("GET", base+"/tree/", nil, map[string]string{"Cookie": "cwh_session=" + cookie, "If-None-Match": etag}); w.Code != 304 {
		t.Fatalf("etag want 304 got %d", w.Code)
	}

	if b := e.do("GET", base+"/blob/main/README.md", nil, cookie, ""); b.Code != 200 || b.json()["kind"] != "text" || len(b.json()["commit"].(string)) != 40 || b.json()["markdown"] == nil {
		t.Fatal(b.Code, b.Body.String())
	}
	if b := e.do("GET", base+"/blob/main/nope.txt", nil, cookie, ""); b.Code != 404 || b.json()["rule"] != "repo.path_not_found" {
		t.Fatal(b.Code, b.Body.String())
	}
	if b := e.do("GET", base+"/blob/nobranch/README.md", nil, cookie, ""); b.Code != 404 || b.json()["rule"] != "repo.ref_not_found" {
		t.Fatal(b.Code, b.Body.String())
	}
	if b := e.do("GET", base+"/blame/main/README.md", nil, cookie, ""); b.Code != 200 || len(b.json()["groups"].([]any)) == 0 {
		t.Fatal(b.Code, b.Body.String())
	}
	cs := e.do("GET", base+"/commits?ref=main", nil, cookie, "")
	items := cs.json()["items"].([]any)
	if cs.Code != 200 || len(items) != 1 || items[0].(map[string]any)["graph"] == nil {
		t.Fatal(cs.Code, cs.Body.String())
	}
	sha := items[0].(map[string]any)["sha"].(string)
	// Search: SHA prefix matches, a miss returns an empty, graph-less page.
	if r := e.do("GET", base+"/commits?ref=main&q="+sha[:7], nil, cookie, ""); r.Code != 200 || len(r.json()["items"].([]any)) != 1 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("GET", base+"/commits?ref=main&q=zzz-no-such-commit", nil, cookie, ""); r.Code != 200 || r.json()["items"] != nil && len(r.json()["items"].([]any)) != 0 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("GET", base+"/commits?ref=main&author=zzz-nobody", nil, cookie, ""); r.Code != 200 || r.json()["items"] != nil && len(r.json()["items"].([]any)) != 0 {
		t.Fatal(r.Code, r.Body.String())
	}
	if c := e.do("GET", base+"/commits/"+sha, nil, cookie, ""); c.Code != 200 || len(c.json()["files"].([]any)) < 2 {
		t.Fatal(c.Code, c.Body.String())
	}
	if c := e.do("GET", base+"/compare/main...main", nil, cookie, ""); c.Code != 200 {
		t.Fatal(c.Code, c.Body.String())
	}
	if c := e.do("GET", base+"/compare/main", nil, cookie, ""); c.Code != 422 {
		t.Fatal(c.Code)
	}
	if b := e.do("GET", base+"/refs/branches", nil, cookie, ""); b.Code != 200 || len(b.json()["items"].([]any)) != 1 {
		t.Fatal(b.Code, b.Body.String())
	}
	if b := e.do("GET", base+"/files/main", nil, cookie, ""); b.Code != 200 || len(b.json()["files"].([]any)) < 2 {
		t.Fatal(b.Code, b.Body.String())
	}

	// raw: nosniff, sandbox CSP, plain text.
	rw := e.do("GET", "/boss/atlas-api/raw/main/README.md", nil, cookie, "")
	if rw.Code != 200 || !strings.HasPrefix(rw.Header().Get("Content-Type"), "text/plain") ||
		rw.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(rw.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatal(rw.Code, rw.Header())
	}

	// Private: anonymous callers and unscoped tokens learn nothing.
	for _, p := range []string{base + "/tree/", base + "/blob/main/README.md", base + "/commits?ref=main"} {
		if w := e.do("GET", p, nil, "", ""); w.Code != 404 {
			t.Fatalf("anonymous %s -> %d", p, w.Code)
		}
	}
	if w := e.do("GET", "/boss/atlas-api/raw/main/README.md", nil, "", ""); w.Code != 404 {
		t.Fatal("raw leaks private repo", w.Code)
	}
	noScope := e.newPAT(cookie, csrf, "nope", "issues:write")
	if w := e.req("GET", base+"/tree/", nil, map[string]string{"Authorization": "Bearer " + noScope}); w.Code != 403 {
		t.Fatal("scope enforced", w.Code)
	}
}
