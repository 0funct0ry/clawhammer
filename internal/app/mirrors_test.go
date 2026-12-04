package app

import (
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/testsupport/gitsrv"
)

func TestMirrorsAPI(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	mira, mcsrf := e.signInAs(boss, bcsrf, "mira")
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas", "visibility": "public"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	src := gitsrv.New(t)
	base := "/api/v1/repos/boss/atlas/mirrors"

	// the private-address guard applies until allow_private is on
	r := e.do("POST", base, map[string]any{"direction": "pull", "url": src.URL}, boss, bcsrf)
	if r.Code != 400 && r.Code != 422 || !strings.Contains(r.Body.String(), "remote.url.private") {
		t.Fatalf("%d %s", r.Code, r.Body.String())
	}
	e.dep.Mirrors.Cfg.AllowPrivate = true
	if r := e.do("GET", base, nil, mira, mcsrf); r.Code != 403 && r.Code != 404 {
		t.Fatalf("non-admin: %d", r.Code)
	}
	r = e.do("POST", base, map[string]any{"direction": "pull", "url": src.URL, "token": "tok-abcdef123456", "interval": 3600}, boss, bcsrf)
	if r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if strings.Contains(r.Body.String(), "tok-abcdef123456") || r.json()["credential_set"] != true {
		t.Fatalf("the token must never be echoed: %s", r.Body.String())
	}
	id := r.json()["id"].(string)
	if l := e.do("GET", base, nil, boss, bcsrf); l.Code != 200 || strings.Contains(l.Body.String(), "tok-abcdef123456") {
		t.Fatal(l.Code, l.Body.String())
	}
	if p := e.do("PATCH", base+"/"+id, map[string]any{"interval": 60}, boss, bcsrf); p.Code != 400 && p.Code != 422 || !strings.Contains(p.Body.String(), "mirror.interval_too_short") {
		t.Fatalf("%d %s", p.Code, p.Body.String())
	}
	if p := e.do("POST", base+"/"+id+"/sync", nil, boss, bcsrf); p.Code != 202 {
		t.Fatal(p.Code, p.Body.String())
	}
	if a := e.do("GET", "/api/v1/admin/mirrors", nil, boss, bcsrf); a.Code != 200 || !strings.Contains(a.Body.String(), "boss/atlas") {
		t.Fatal(a.Code, a.Body.String())
	}
	if a := e.do("GET", "/api/v1/admin/mirrors", nil, mira, mcsrf); a.Code != 403 {
		t.Fatalf("admin list: %d", a.Code)
	}
	if c := e.do("POST", base+"/"+id+"/convert", nil, boss, bcsrf); c.Code != 204 {
		t.Fatal(c.Code, c.Body.String())
	}
	if g := e.do("GET", base+"/"+id, nil, boss, bcsrf); g.Code != 404 {
		t.Fatalf("converted Mirror is gone: %d", g.Code)
	}
}
