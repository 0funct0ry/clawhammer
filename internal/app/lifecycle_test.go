package app

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func TestArchiveBlocksWrites(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	e.do("POST", "/api/v1/repos", map[string]any{"name": "old"}, sarah, scsrf)
	if w := e.do("PUT", "/api/v1/repos/sarah/old/archived", map[string]any{"archived": true}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	w := e.do("GET", "/api/v1/repos/sarah/old", nil, sarah, "")
	if w.json()["repo"].(map[string]any)["is_archived"] != true {
		t.Fatal("not archived", w.Body.String())
	}
	if w := e.do("POST", "/api/v1/repos/sarah/old/issues", map[string]any{"title": "x"}, sarah, scsrf); w.Code < 400 {
		t.Fatal("issue creation must be refused on an archived repo", w.Code)
	}
	if w := e.do("PUT", "/api/v1/repos/sarah/old/archived", map[string]any{"archived": false}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/repos/sarah/old/issues", map[string]any{"title": "x"}, sarah, scsrf); w.Code != 201 {
		t.Fatal("issue after unarchive", w.Code, w.Body.String())
	}
}

func TestSoftDeleteRestorePurge(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	w := e.do("POST", "/api/v1/repos", map[string]any{"name": "gone"}, sarah, scsrf)
	id := w.json()["repo"].(map[string]any)["id"].(string)
	e.do("DELETE", "/api/v1/repos/sarah/gone", nil, sarah, scsrf)
	// The name stays reserved while soft-deleted.
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "gone"}, sarah, scsrf); w.Code != 409 {
		t.Fatal("name must stay reserved", w.Code)
	}
	if w := e.do("POST", "/api/v1/admin/repos/"+id+"/restore", nil, sarah, scsrf); w.Code == 200 {
		t.Fatal("non-admin must not restore")
	}
	if w := e.do("GET", "/api/v1/admin/repos-deleted", nil, boss, bcsrf); w.Code != 200 || len(w.json()["repos"].([]any)) != 1 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/admin/repos/"+id+"/restore", nil, boss, bcsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/sarah/gone", nil, sarah, ""); w.Code != 200 {
		t.Fatal("restored repo must load", w.Code)
	}
	e.do("DELETE", "/api/v1/repos/sarah/gone", nil, sarah, scsrf)
	n, err := e.dep.Repos.Purge(context.Background(), -1)
	if err != nil || n != 0 {
		t.Fatal("fresh delete must not purge", n, err)
	}
	e.dep.Repos.Now = func() time.Time { return time.Now().Add(8 * 24 * time.Hour) }
	if n, err := e.dep.Repos.Purge(context.Background(), 0); err != nil || n != 1 {
		t.Fatal("expired delete must purge", n, err)
	}
}

func TestTransferNeedsAcceptance(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	e.do("POST", "/api/v1/repos", map[string]any{"name": "mover"}, sarah, scsrf)
	if w := e.do("POST", "/api/v1/repos/sarah/mover/transfer", map[string]any{"owner": "tom"}, sarah, scsrf); w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("POST", "/api/v1/repos/sarah/mover/transfer", map[string]any{"owner": "tom"}, sarah, scsrf); w.Code != 409 {
		t.Fatal("second pending must conflict", w.Code)
	}
	if w := e.do("GET", "/api/v1/repos/sarah/mover", nil, sarah, ""); w.Code != 200 {
		t.Fatal("repo stays usable while pending", w.Code)
	}
	if w := e.do("GET", "/api/v1/user/transfers", nil, tom, ""); len(w.json()["transfers"].([]any)) != 1 {
		t.Fatal(w.Body.String())
	}
	if w := e.do("POST", "/api/v1/repos/sarah/mover/transfer/accept", nil, sarah, scsrf); w.Code != 403 {
		t.Fatal("only the target may accept", w.Code)
	}
	if w := e.do("POST", "/api/v1/repos/sarah/mover/transfer/reject", nil, tom, tcsrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	e.do("POST", "/api/v1/repos/sarah/mover/transfer", map[string]any{"owner": "tom"}, sarah, scsrf)
	if w := e.do("POST", "/api/v1/repos/sarah/mover/transfer/accept", nil, tom, tcsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/tom/mover", nil, tom, ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	// Expiry closes a request.
	e.do("POST", "/api/v1/repos", map[string]any{"name": "late"}, sarah, scsrf)
	e.do("POST", "/api/v1/repos/sarah/late/transfer", map[string]any{"owner": "tom"}, sarah, scsrf)
	e.dep.Repos.Now = func() time.Time { return time.Now().Add(8 * 24 * time.Hour) }
	if w := e.do("POST", "/api/v1/repos/sarah/late/transfer/accept", nil, tom, tcsrf); w.Code != 404 {
		t.Fatal("expired request must not be accepted", w.Code)
	}
}

func TestGitRedirectAfterRename(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	e.do("POST", "/api/v1/repos", map[string]any{"name": "before", "visibility": "public"}, sarah, scsrf)
	if w := e.do("POST", "/api/v1/repos/sarah/before/rename", map[string]any{"name": "after"}, sarah, scsrf); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	w := e.do("GET", "/sarah/before.git/info/refs?service=git-upload-pack", nil, "", "")
	if w.Code != 301 || w.Header().Get("Location") != "/sarah/after.git/info/refs?service=git-upload-pack" {
		t.Fatal(w.Code, w.Header().Get("Location"))
	}
	w = e.do("POST", "/sarah/before.git/git-upload-pack", nil, "", "")
	if w.Code != 308 || w.Header().Get("Location") != "/sarah/after.git/git-upload-pack" {
		t.Fatal(w.Code, w.Header().Get("Location"))
	}
	// A new Repository at the old name supersedes the redirect.
	e.do("POST", "/api/v1/repos", map[string]any{"name": "before", "visibility": "public"}, sarah, scsrf)
	if w := e.do("GET", "/sarah/before.git/info/refs?service=git-upload-pack", nil, "", ""); w.Code != 200 {
		t.Fatal("new repo must own the old name", w.Code)
	}
}

func TestUseTemplate(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	sarah, scsrf := e.signInAs(boss, bcsrf, "sarah")
	tom, tcsrf := e.signInAs(boss, bcsrf, "tom")
	e.do("POST", "/api/v1/repos", map[string]any{"name": "starter", "visibility": "public", "readme": true}, sarah, scsrf)
	// Not a template yet.
	if w := e.do("POST", "/api/v1/repos", map[string]any{"name": "app", "template": "sarah/starter"}, tom, tcsrf); w.Code != 422 {
		t.Fatal("non-template must be refused", w.Code, w.Body.String())
	}
	e.do("POST", "/api/v1/repos/sarah/starter/labels", map[string]any{"name": "triage", "color": "#112233"}, sarah, scsrf)
	e.do("PUT", "/api/v1/repos/sarah/starter/contents/.clawhammer/pipelines/ci.yaml", map[string]any{"message": "ci", "content": b64("name: ci\n")}, sarah, scsrf)
	e.do("PUT", "/api/v1/repos/sarah/starter/template", map[string]any{"template": true}, sarah, scsrf)
	w := e.do("POST", "/api/v1/repos", map[string]any{"name": "app", "template": "sarah/starter"}, tom, tcsrf)
	if w.Code != 201 || w.json()["generated_from"] == nil {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/tom/app/contents/.clawhammer/pipelines/ci.yaml", nil, tom, ""); w.Code != 200 {
		t.Fatal("pipeline file must be copied", w.Code)
	}
	w = e.do("GET", "/api/v1/repos/tom/app/commits", nil, tom, "")
	if !bytes.Contains(w.Body.Bytes(), []byte("Initial commit from template sarah/starter")) || bytes.Count(w.Body.Bytes(), []byte(`"subject"`)) != 1 {
		t.Fatal("expected one initial commit from the template", w.Body.String())
	}
	if w := e.do("GET", "/api/v1/repos/tom/app/labels", nil, tom, ""); !bytes.Contains(w.Body.Bytes(), []byte("triage")) {
		t.Fatal("labels must be copied", w.Body.String())
	}
}
