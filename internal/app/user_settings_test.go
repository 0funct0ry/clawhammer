package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserSettingsAPI(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")

	// Public profile and preferences.
	if w := e.do("PATCH", "/api/v1/user/profile", map[string]any{"display_name": "Sarah K", "bio": "hi", "website": "ftp://x", "location": "Pune"}, sarah, scsrf); w.Code != 422 {
		t.Fatal("website scheme must be validated", w.Code, w.Body.String())
	}
	if w := e.do("PATCH", "/api/v1/user/profile", map[string]any{"display_name": "Sarah K", "bio": "hi", "website": "https://s.dev", "location": "Pune"}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/users/sarah", nil, "", ""); w.json()["user"].(map[string]any)["bio"] != "hi" {
		t.Fatal(w.Body.String())
	}
	if w := e.do("PUT", "/api/v1/user/preferences", map[string]any{"theme": "dark", "tab_size": 2, "diff_view": "split"}, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("PUT", "/api/v1/user/preferences", map[string]any{"theme": "neon", "tab_size": 2, "diff_view": "split"}, sarah, scsrf); w.Code != 422 {
		t.Fatal(w.Code)
	}
	w := e.do("GET", "/api/v1/user", nil, sarah, "")
	if u := w.json()["user"].(map[string]any); u["theme"] != "dark" || u["tab_size"].(float64) != 2 {
		t.Fatal("preferences must follow the user", w.Body.String())
	}
	if p := e.do("GET", "/api/v1/users/sarah", nil, "", "").json()["user"].(map[string]any); p["theme"] != nil {
		t.Fatal("preferences are private", p)
	}

	// Sessions: list, then revoke a second one.
	second := e.do("POST", "/api/v1/auth/sign-in", map[string]string{"login": "sarah", "password": "long enough pw"}, "", "").cookie()
	w = e.do("GET", "/api/v1/user/sessions", nil, sarah, "")
	ss := w.json()["sessions"].([]any)
	if len(ss) != 2 || w.json()["current"] == "" {
		t.Fatal(w.Body.String())
	}
	cur := w.json()["current"].(string)
	for _, s := range ss {
		if id := s.(map[string]any)["id"].(string); id != cur {
			if w := e.do("DELETE", "/api/v1/user/sessions/"+id, nil, sarah, scsrf); w.Code != 204 {
				t.Fatal(w.Code, w.Body.String())
			}
		}
	}
	if w := e.do("GET", "/api/v1/user", nil, second, ""); w.Code != 401 {
		t.Fatal("revoked session must stop working", w.Code)
	}

	// Emails: add, verify, make primary.
	w = e.do("POST", "/api/v1/user/emails", map[string]any{"email": "sarah@work.io"}, sarah, scsrf)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	tok := w.json()["verification_token"].(string)
	if w := e.do("POST", "/api/v1/user/emails", map[string]any{"email": "b@x.io"}, sarah, scsrf); w.Code != 409 {
		t.Fatal("address of another user must conflict", w.Code)
	}
	list := e.do("GET", "/api/v1/user/emails", nil, sarah, "").json()["emails"].([]any)
	id := list[1].(map[string]any)["id"].(string)
	if w := e.do("POST", "/api/v1/user/emails/"+id+"/primary", nil, sarah, scsrf); w.Code != 422 {
		t.Fatal("unverified must not become primary", w.Code)
	}
	if w := e.do("POST", "/api/v1/user/emails/verify", map[string]any{"token": "nope"}, sarah, scsrf); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := e.do("POST", "/api/v1/user/emails/verify", map[string]any{"token": tok}, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/user/emails/"+id+"/primary", nil, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	list = e.do("GET", "/api/v1/user/emails", nil, sarah, "").json()["emails"].([]any)
	if list[0].(map[string]any)["email"] != "sarah@work.io" || list[1].(map[string]any)["email"] != "sarah@x.io" {
		t.Fatal(list)
	}

	// Avatar upload and serve.
	png := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0}, 32)...)
	req := httptest.NewRequest("PUT", "/api/v1/user/avatar", bytes.NewReader(png))
	req.AddCookie(&http.Cookie{Name: "cwh_session", Value: sarah})
	req.Header.Set("X-Clawhammer-CSRF", scsrf)
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != 204 {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if w := e.do("GET", "/api/v1/avatars/sarah", nil, "", ""); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatal(w.Code, w.Header())
	}
	if w := e.do("GET", "/api/v1/avatars/tom", nil, "", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}

	// Account deletion: needs the password and no Repositories.
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "keep"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code)
	}
	if w := e.do("DELETE", "/api/v1/user", map[string]any{"password": "wrong"}, sarah, scsrf); w.Code != 401 {
		t.Fatal("wrong password", w.Code)
	}
	if w := e.do("DELETE", "/api/v1/user", map[string]any{"password": "long enough pw"}, sarah, scsrf); w.Code != 409 {
		t.Fatal("owning repos must block", w.Code)
	}
	if w := e.do("DELETE", "/api/v1/repos/sarah/keep", nil, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := e.do("DELETE", "/api/v1/user", map[string]any{"password": "long enough pw"}, sarah, scsrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/users/sarah", nil, "", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}
