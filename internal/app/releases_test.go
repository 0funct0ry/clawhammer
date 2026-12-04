package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func (e *env) raw(method, path string, body []byte, hdr map[string]string, cookie, csrf string) resp {
	e.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "cwh_session", Value: cookie})
	}
	if csrf != "" {
		req.Header.Set("X-Clawhammer-CSRF", csrf)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return resp{w}
}

func TestReleasesEndToEnd(t *testing.T) {
	e := newEnv(t, "invite")
	boss, csrf := e.setup()
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "demo", "visibility": "public", "readme": true}, boss, csrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	base := "/api/v1/repos/boss/demo"

	r := e.do("POST", base+"/releases", map[string]any{"tag_name": "v1.0.0", "draft": true, "notes": "first"}, boss, csrf)
	if r.Code != 201 || r.json()["draft"] != true {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", base+"/releases", map[string]any{"tag_name": "v1.0.0"}, boss, csrf); r.Code != 409 || r.json()["rule"] != "release.tag_taken" {
		t.Fatal(r.Code, r.Body.String())
	}
	up := e.raw("POST", base+"/releases/v1.0.0/assets?name=app.tgz", []byte("0123456789"), map[string]string{"Content-Type": "application/gzip"}, boss, csrf)
	if up.Code != 201 || up.json()["size"].(float64) != 10 {
		t.Fatal(up.Code, up.Body.String())
	}
	// drafts and their assets are a uniform 404 for the anonymous
	for _, p := range []string{base + "/releases/v1.0.0", "/boss/demo/releases/download/v1.0.0/app.tgz", base + "/releases/latest"} {
		if w := e.do("GET", p, nil, "", ""); w.Code != 404 {
			t.Fatalf("%s: %d", p, w.Code)
		}
	}
	if w := e.do("GET", base+"/releases", nil, "", ""); w.Code != 200 || len(w.json()["items"].([]any)) != 0 {
		t.Fatalf("draft hidden from list: %s", w.Body.String())
	}
	if w := e.do("GET", base+"/releases", nil, boss, csrf); len(w.json()["items"].([]any)) != 1 {
		t.Fatalf("writer sees drafts: %s", w.Body.String())
	}

	pub := e.do("PATCH", base+"/releases/v1.0.0", map[string]any{"draft": false}, boss, csrf)
	if pub.Code != 200 || pub.json()["draft"] != false || pub.json()["latest"] != true || pub.json()["target_sha"] == "" {
		t.Fatal(pub.Code, pub.Body.String())
	}
	if w := e.do("PATCH", base+"/releases/v1.0.0", map[string]any{"tag_name": "x"}, boss, csrf); w.Code != 409 || w.json()["rule"] != "release.tag_immutable" {
		t.Fatal(w.Code, w.Body.String())
	}

	d := e.do("GET", "/boss/demo/releases/download/v1.0.0/app.tgz", nil, "", "")
	if d.Code != 200 || d.Body.String() != "0123456789" || d.Header().Get("X-Content-Type-Options") != "nosniff" ||
		d.Header().Get("Content-Security-Policy") != "sandbox" || !strings.HasPrefix(d.Header().Get("Content-Disposition"), "attachment") {
		t.Fatal(d.Code, d.Body.String())
	}
	rg := e.raw("GET", "/boss/demo/releases/download/v1.0.0/app.tgz", nil, map[string]string{"Range": "bytes=2-4"}, "", "")
	if rg.Code != 206 || rg.Body.String() != "234" {
		t.Fatal(rg.Code, rg.Body.String())
	}
	e.raw("HEAD", "/boss/demo/releases/download/v1.0.0/app.tgz", nil, nil, "", "")
	l := e.do("GET", "/boss/demo/releases/latest/download/app.tgz", nil, "", "")
	if l.Code != 302 || l.Header().Get("Location") != "/boss/demo/releases/download/v1.0.0/app.tgz" {
		t.Fatal(l.Code, l.Body.String())
	}
	got := e.do("GET", base+"/releases/latest", nil, "", "")
	assets := got.json()["assets"].([]any)
	if got.Code != 200 || len(assets) != 2 { // app.tgz + generated checksums.txt
		t.Fatal(got.Code, got.Body.String())
	}
	if dl := assets[0].(map[string]any)["downloads"].(float64); dl != 1 { // one full GET; the range at offset 2 and HEAD do not count
		t.Fatalf("downloads = %v", dl)
	}
	cs := e.do("GET", "/boss/demo/releases/download/v1.0.0/checksums.txt", nil, "", "")
	if cs.Code != 200 || !strings.HasSuffix(cs.Body.String(), "  app.tgz\n") {
		t.Fatal(cs.Code, cs.Body.String())
	}
	z := e.do("GET", "/boss/demo/archive/v1.0.0.zip", nil, "", "")
	if z.Code != 200 || !strings.Contains(z.Header().Get("Cache-Control"), "immutable") {
		t.Fatal(z.Code, z.Header())
	}
	if f := e.do("GET", "/boss/demo/releases.atom", nil, "", ""); f.Code != 200 || !strings.Contains(f.Body.String(), "v1.0.0") {
		t.Fatal(f.Code, f.Body.String())
	}
	// delete with the tag
	if w := e.do("DELETE", base+"/releases/v1.0.0?delete_tag=true", nil, boss, csrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/boss/demo/archive/v1.0.0.zip", nil, "", ""); w.Code != 404 {
		t.Fatalf("tag deleted: %d", w.Code)
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(`{}`), &m)
}
