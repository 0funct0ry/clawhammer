package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOrgProfileAvatarAndAuditLog(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	if w := e.do("POST", "/api/v1/orgs", map[string]any{"slug": "northwind"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	if w := e.do("PATCH", "/api/v1/orgs/northwind", map[string]any{"website": "ftp://x"}, sarah, scsrf); w.Code != 422 {
		t.Fatal("website scheme must be validated", w.Code)
	}
	w := e.do("PATCH", "/api/v1/orgs/northwind", map[string]any{"website": "https://nw.dev", "location": "Pune"}, sarah, scsrf)
	if w.Code != 200 || w.json()["org"].(map[string]any)["website"] != "https://nw.dev" || w.json()["org"].(map[string]any)["location"] != "Pune" {
		t.Fatal(w.Code, w.Body.String())
	}

	put := func(cookie, csrf string, body []byte) int {
		req := httptest.NewRequest("PUT", "/api/v1/orgs/northwind/avatar", bytes.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "cwh_session", Value: cookie})
		req.Header.Set("X-Clawhammer-CSRF", csrf)
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		return rec.Code
	}
	png := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 32)...)
	if c := put(tom, tcsrf, png); c != 403 && c != 404 {
		t.Fatal("non-owner must be refused", c)
	}
	if c := put(sarah, scsrf, []byte("not an image")); c != 422 {
		t.Fatal("type must be validated", c)
	}
	if c := put(sarah, scsrf, png); c != 204 {
		t.Fatal(c)
	}
	if w := e.do("GET", "/api/v1/avatars/northwind", nil, "", ""); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatal(w.Code, w.Header())
	}
	if w := e.do("GET", "/api/v1/orgs/northwind", nil, "", ""); w.json()["org"].(map[string]any)["has_avatar"] != true {
		t.Fatal(w.Body.String())
	}
	if w := e.do("DELETE", "/api/v1/orgs/northwind/avatar", nil, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := e.do("GET", "/api/v1/avatars/northwind", nil, "", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}

	// Audit log: owners only, scoped to this Organization.
	if w := e.do("GET", "/api/v1/orgs/northwind/audit-log", nil, tom, ""); w.Code == 200 {
		t.Fatal("non-owner must not read the audit log")
	}
	w = e.do("GET", "/api/v1/orgs/northwind/audit-log", nil, sarah, "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	seen := map[string]bool{}
	for _, x := range w.json()["entries"].([]any) {
		seen[x.(map[string]any)["action"].(string)] = true
	}
	if !seen["org.update"] || !seen["org.avatar"] {
		t.Fatal("expected org.update and org.avatar entries", seen)
	}
}

func TestOrgLabelsAreInherited(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	e.do("POST", "/api/v1/orgs", map[string]any{"slug": "acme"}, sarah, scsrf)
	if w := e.do("POST", "/api/v1/orgs/acme/repos", map[string]any{"name": "app", "visibility": "private"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	if w := e.do("POST", "/api/v1/orgs/acme/labels", map[string]any{"name": "needs-design", "color": "#D73A4A"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	w := e.do("GET", "/api/v1/repos/acme/app/labels", nil, sarah, "")
	ls, _ := w.json()["labels"].([]any)
	if w.Code != 200 || len(ls) != 9 || lbl(ls, "needs-design")["name"] != "needs-design" || lbl(ls, "needs-design")["inherited"] != true {
		t.Fatal("org label must be listed on the Repository", w.Body.String())
	}
	w = e.do("POST", "/api/v1/repos/acme/app/issues", map[string]any{"title": "boom", "labels": []string{"needs-design"}}, sarah, scsrf)
	if w.Code != 201 {
		t.Fatal("applying an org label must work", w.Code, w.Body.String())
	}
	w = e.do("GET", "/api/v1/repos/acme/app/labels", nil, sarah, "")
	ls, _ = w.json()["labels"].([]any)
	if len(ls) != 9 || lbl(ls, "needs-design")["inherited"] == true {
		t.Fatal("after first use the Repository owns a copy", w.Body.String())
	}
}

func lbl(ls []any, name string) map[string]any {
	for _, x := range ls {
		if m := x.(map[string]any); m["name"] == name {
			return m
		}
	}
	return map[string]any{}
}
