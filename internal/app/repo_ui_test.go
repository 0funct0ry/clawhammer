package app

import "testing"

func TestStarWatchTopics(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "demo", "visibility": "public"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "hid", "visibility": "private"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("GET", "/api/v1/repos/boss/demo", nil, boss, bcsrf); r.json()["stats"] == nil {
		t.Fatal("stats missing")
	}
	social := func(cookie, csrf string) map[string]any {
		r := e.do("GET", "/api/v1/repos/boss/demo", nil, cookie, csrf)
		if r.Code != 200 {
			t.Fatal(r.Code, r.Body.String())
		}
		return r.json()["social"].(map[string]any)
	}
	if r := e.do("PUT", "/api/v1/user/starred/boss/demo", nil, sarah, scsrf); r.Code != 204 {
		t.Fatal(r.Code, r.Body.String())
	}
	if s := social(sarah, scsrf); s["stars"].(float64) != 1 || s["starred"] != true {
		t.Fatal(s)
	}
	if s := social("", ""); s["starred"] != false || s["stars"].(float64) != 1 {
		t.Fatal(s)
	}
	// A private Repository cannot be starred by an outsider.
	if r := e.do("PUT", "/api/v1/user/starred/boss/hid", nil, sarah, scsrf); r.Code != 404 {
		t.Fatal(r.Code)
	}
	if r := e.do("GET", "/api/v1/user/starred", nil, sarah, scsrf); r.Code != 200 || len(r.json()["repos"].([]any)) != 1 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("DELETE", "/api/v1/user/starred/boss/demo", nil, sarah, scsrf); r.Code != 204 {
		t.Fatal(r.Code)
	}
	if r := e.do("PUT", "/api/v1/repos/boss/demo/subscription", map[string]any{"mode": "bogus"}, sarah, scsrf); r.Code != 422 && r.Code != 400 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("PUT", "/api/v1/repos/boss/demo/subscription", map[string]any{"mode": "all"}, sarah, scsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if s := social(sarah, scsrf); s["watching"] != "all" || s["watchers"].(float64) != 1 {
		t.Fatal(s)
	}
	if r := e.do("DELETE", "/api/v1/repos/boss/demo/subscription", nil, sarah, scsrf); r.Code != 200 {
		t.Fatal(r.Code)
	}

	// Topics and website need admin rights and validate input.
	body := map[string]any{"topics": []string{"Go", "git"}, "website": "https://x.io"}
	if r := e.do("PATCH", "/api/v1/repos/boss/demo", body, sarah, scsrf); r.Code != 403 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("PATCH", "/api/v1/repos/boss/demo", map[string]any{"website": "javascript:x"}, boss, bcsrf); r.Code < 400 {
		t.Fatal(r.Code)
	}
	if r := e.do("PATCH", "/api/v1/repos/boss/demo", body, boss, bcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	s := social(boss, bcsrf)
	if tp := s["topics"].([]any); len(tp) != 2 || tp[0] != "git" || s["website"] != "https://x.io" {
		t.Fatal(s)
	}
}
