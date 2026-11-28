package app

import (
	"bytes"
	"encoding/base64"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"testing"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

func TestWebEdit(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	e.do("POST", "/api/v1/repos", map[string]any{"name": "site", "readme": true}, sarah, scsrf)
	base := "/api/v1/repos/sarah/site"

	w := e.do("GET", base+"/contents/README.md", nil, sarah, "")
	if w.Code != 200 || w.json()["editable"] != true {
		t.Fatal(w.Code, w.Body.String())
	}
	sha := w.json()["sha"].(string)

	// Update, then the old sha is stale.
	if w := e.do("PUT", base+"/contents/README.md", map[string]any{"message": "Edit", "content": b64("# new\n"), "sha": sha, "signoff": true}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("PUT", base+"/contents/README.md", map[string]any{"message": "Again", "content": b64("x"), "sha": sha}, sarah, scsrf); w.Code != 409 {
		t.Fatal("stale sha must conflict", w.Code, w.Body.String())
	}
	// Create in a new directory, refuse duplicates and bad paths.
	if w := e.do("PUT", base+"/contents/docs/a/b.txt", map[string]any{"message": "Add", "content": b64("hi")}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("PUT", base+"/contents/docs/a/b.txt", map[string]any{"message": "Add", "content": b64("hi")}, sarah, scsrf); w.Code != 409 {
		t.Fatal("create over existing must conflict", w.Code)
	}
	if w := e.do("PUT", base+"/contents/docs/a/b.txt/c", map[string]any{"message": "Add", "content": b64("hi")}, sarah, scsrf); w.Code != 409 {
		t.Fatal("file under a file must conflict", w.Code)
	}
	if w := e.do("PUT", base+"/contents/.git/config", map[string]any{"message": "Add", "content": b64("hi")}, sarah, scsrf); w.Code != 422 {
		t.Fatal(".git path must be refused", w.Code)
	}
	// Rename.
	g := e.do("GET", base+"/contents/docs/a/b.txt", nil, sarah, "").json()["sha"].(string)
	if w := e.do("PUT", base+"/contents/docs/c.txt", map[string]any{"message": "Move", "content": b64("hi"), "sha": g, "from_path": "docs/a/b.txt"}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", base+"/contents/docs/a/b.txt", nil, sarah, ""); w.Code != 404 {
		t.Fatal("renamed source must be gone", w.Code)
	}
	// Delete.
	c := e.do("GET", base+"/contents/docs/c.txt", nil, sarah, "").json()["sha"].(string)
	if w := e.do("DELETE", base+"/contents/docs/c.txt", map[string]any{"message": "Rm", "sha": c}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	// New branch leaves main alone.
	if w := e.do("PUT", base+"/contents/n.txt", map[string]any{"message": "N", "content": b64("n"), "new_branch": "sarah-patch-1"}, sarah, scsrf); w.Code != 201 || w.json()["new_branch"] != true {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", base+"/contents/n.txt", nil, sarah, ""); w.Code != 404 {
		t.Fatal("main must not have n.txt", w.Code)
	}
	if w := e.do("GET", base+"/contents/n.txt?ref=sarah-patch-1", nil, sarah, ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	// A user without write cannot edit.
	if w := e.do("PUT", base+"/contents/z.txt", map[string]any{"message": "Z", "content": b64("z")}, tom, tcsrf); w.Code < 400 {
		t.Fatal("no-write edit must fail", w.Code)
	}
	// Protection: require_pr blocks direct commits but not a new branch.
	e.do("POST", base+"/protection", map[string]any{"pattern": "main", "rules": map[string]any{"require_pr": true}}, sarah, scsrf)
	w = e.do("GET", base+"/contents/README.md", nil, sarah, "")
	if p := w.json()["preview"].(map[string]any); p["direct_allowed"] != false || p["rule"] != "protection.require_pr" {
		t.Fatal(w.Body.String())
	}
	if w := e.do("PUT", base+"/contents/y.txt", map[string]any{"message": "Y", "content": b64("y")}, sarah, scsrf); w.Code != 403 {
		t.Fatal("protected branch must refuse", w.Code, w.Body.String())
	}
	if w := e.do("PUT", base+"/contents/y.txt", map[string]any{"message": "Y", "content": b64("y"), "new_branch": "sarah-patch-2"}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	// Tags are read-only.
	if w := e.do("PUT", base+"/contents/y.txt", map[string]any{"message": "Y", "content": b64("y"), "branch": "v1"}, sarah, scsrf); w.Code != 422 {
		t.Fatal("unknown/tag ref must be refused", w.Code)
	}
	// Archived repositories refuse edits.
	e.do("PUT", base+"/archived", map[string]any{"archived": true}, sarah, scsrf)
	if w := e.do("PUT", base+"/contents/q.txt", map[string]any{"message": "Q", "content": b64("q"), "new_branch": "q"}, sarah, scsrf); w.Code != 403 {
		t.Fatal("archived must refuse", w.Code, w.Body.String())
	}
}

func (e *env) upload(path string, fields [][2]string, files [][2]string, cookie, csrf string) resp {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, f := range fields {
		_ = mw.WriteField(f[0], f[1])
	}
	for _, f := range files {
		_ = mw.WriteField("paths", f[0])
		fw, _ := mw.CreateFormFile("files", "f")
		_, _ = fw.Write([]byte(f[1]))
	}
	_ = mw.Close()
	req := httptest.NewRequest("POST", path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.AddCookie(&http.Cookie{Name: "cwh_session", Value: cookie})
	req.Header.Set("X-Clawhammer-CSRF", csrf)
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return resp{w}
}

func TestWebUpload(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	e.do("POST", "/api/v1/repos", map[string]any{"name": "up", "readme": true}, sarah, scsrf)
	url := "/api/v1/repos/sarah/up/contents"
	msg := [][2]string{{"message", "Upload"}}
	if w := e.upload(url, msg, [][2]string{{"assets/a.txt", "a"}, {"assets/img/b.bin", "\x00\x01"}}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/sarah/up/contents/assets/a.txt", nil, sarah, ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	// Existing paths conflict unless overwrite is confirmed.
	if w := e.upload(url, msg, [][2]string{{"assets/a.txt", "changed"}}, sarah, scsrf); w.Code != 409 {
		t.Fatal("existing file must conflict", w.Code)
	}
	if w := e.upload(url, append([][2]string{{"overwrite", "true"}}, msg...), [][2]string{{"assets/a.txt", "changed"}}, sarah, scsrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, bad := range []string{"../x", "/abs", "a/.git/b", "a//b"} {
		if w := e.upload(url, msg, [][2]string{{bad, "x"}}, sarah, scsrf); w.Code != 422 {
			t.Fatal("bad path accepted", bad, w.Code)
		}
	}
	if w := e.upload(url, msg, [][2]string{{"dup", "1"}, {"dup", "2"}}, sarah, scsrf); w.Code != 422 {
		t.Fatal("duplicate paths must be refused", w.Code)
	}
	// The result is a valid repository per real git.
	if _, err := exec.LookPath("git"); err == nil {
		matches, _ := filepath.Glob(filepath.Join(e.dir, "repos", "*", "*.git"))
		for _, m := range matches {
			if out, err := exec.Command("git", "-C", m, "fsck", "--strict").CombinedOutput(); err != nil {
				t.Fatal(string(out))
			}
		}
	}
}

func TestCodeownersCheckAndLimits(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	e.signInAs(boss, bcsrf, "tom")
	e.do("POST", "/api/v1/repos", map[string]any{"name": "co", "readme": true}, sarah, scsrf)
	w := e.do("POST", "/api/v1/repos/sarah/co/codeowners/check", map[string]any{"content": "*.go @tom @ghost\ndocs/ @nobody/team\n"}, sarah, scsrf)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	got := w.json()["unknown"].([]any)
	if len(got) != 2 || got[0] != "ghost" || got[1] != "nobody/team" {
		t.Fatal("unknown owners wrong", w.Body.String())
	}
	// A file over the edit limit is refused.
	e.dep.WebEdit.MaxEditBytes = 10
	g := e.do("GET", "/api/v1/repos/sarah/co/contents/README.md", nil, sarah, "").json()["sha"].(string)
	if w := e.do("PUT", "/api/v1/repos/sarah/co/contents/README.md", map[string]any{"message": "big", "content": b64("0123456789ABCDEF"), "sha": g}, sarah, scsrf); w.Code != 422 {
		t.Fatal("oversize edit must be refused", w.Code, w.Body.String())
	}
}
