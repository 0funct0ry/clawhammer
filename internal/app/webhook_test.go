package app

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/store"
)

const hookYAML = "version: 1\nname: hooked\non:\n  webhook:\n    secret: HOOK_SECRET\njobs:\n  a:\n    steps:\n      - run: echo hi\n"
const hookTOML = "version = 1\nname = 'hooked'\n[on.webhook]\nsecret = 'HOOK_SECRET'\n[jobs.a]\n[[jobs.a.steps]]\nrun = 'echo hi'\n"

func sign(secret string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return "sha256=" + hex.EncodeToString(m.Sum(nil))
}

type hookResp struct {
	code int
	body string
}

func hook(e *env, path string, body []byte, hdr map[string]string) hookResp {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return hookResp{w.Code, w.Body.String()}
}

func hookEnv(t *testing.T, file, content string) (*env, string, string, string) {
	e, base, ck, csrf := pipelinesEnv(t)
	putFile(t, e, base, file, content, "", "", ck, csrf)
	if _, err := e.dep.Store.DB.ExecContext(context.Background(), `UPDATE repos SET visibility = 'public'`); err != nil {
		t.Fatal(err)
	}
	if w := e.do("PUT", base+"/secrets/HOOK_SECRET", map[string]any{"value": "whsec-0123456789"}, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	return e, base, ck, csrf
}

func TestWebhookTriggersWithValidSignatureOnly(t *testing.T) {
	for name, c := range map[string][2]string{"yaml": {".clawhammer/pipelines/hooked.yaml", hookYAML}, "toml": {".clawhammer/pipelines/hooked.toml", hookTOML}} {
		t.Run(name, func(t *testing.T) {
			e, base, _, _ := hookEnv(t, c[0], c[1])
			url := base + "/pipelines/hooked/hooks"
			body := []byte(`{"anything":"the body is not exposed to the Pipeline"}`)

			// no session, no token: authenticated by HMAC only
			r := hook(e, url, body, map[string]string{"X-Clawhammer-Signature": sign("whsec-0123456789", body)})
			if r.code != 202 || !strings.Contains(r.body, `"number":1`) || !strings.Contains(r.body, "/sarah/site/runs/1") {
				t.Fatalf("%d %s", r.code, r.body)
			}
			// the GitHub-style alias header works too
			if r := hook(e, url, body, map[string]string{"X-Hub-Signature-256": sign("whsec-0123456789", body)}); r.code != 202 || !strings.Contains(r.body, `"number":2`) {
				t.Fatalf("%d %s", r.code, r.body)
			}
			q := e.dep.Store.Q()
			repo, _ := q.RepoByPath(context.Background(), "sarah", "site")
			rn, _ := q.RunByNumber(context.Background(), repo.ID, 1)
			if rn.Trigger != "webhook" || rn.Title != "Webhook run" || rn.Ref != "refs/heads/main" || !strings.Contains(rn.SpecSnapshot, `"ActorKind":"system"`) || strings.Contains(rn.SpecSnapshot, "anything") {
				t.Fatalf("%+v", rn)
			}
			// bad, missing, malformed and wrong-body signatures are 401 on a public Repository
			for _, h := range []map[string]string{
				{"X-Clawhammer-Signature": sign("wrong-secret", body)}, {}, {"X-Clawhammer-Signature": "sha256=zz"}, {"X-Clawhammer-Signature": hex.EncodeToString([]byte("nope"))},
				{"X-Clawhammer-Signature": sign("whsec-0123456789", []byte("different body"))},
			} {
				if r := hook(e, url, body, h); r.code != 401 {
					t.Fatalf("%v: %d %s", h, r.code, r.body)
				}
			}
			if runs, _ := q.ListRuns(context.Background(), store.RunFilter{RepoID: repo.ID}); len(runs) != 2 {
				t.Fatalf("refused requests must not create Runs: %d", len(runs))
			}
		})
	}
}

func TestWebhookRefusalsAreIndistinguishable404s(t *testing.T) {
	e, base, ck, csrf := hookEnv(t, ".clawhammer/pipelines/hooked.yaml", hookYAML)
	putFile(t, e, base, ".clawhammer/pipelines/plain.yaml", "version: 1\nname: plain\njobs:\n  a:\n    steps:\n      - run: x\n", "", "", ck, csrf)
	body := []byte("{}")
	good := map[string]string{"X-Clawhammer-Signature": sign("whsec-0123456789", body)}

	cases := map[string]hookResp{
		"unknown repository": hook(e, "/api/v1/repos/sarah/nope/pipelines/hooked/hooks", body, good),
		"unknown pipeline":   hook(e, base+"/pipelines/zzz/hooks", body, good),
		"no webhook trigger": hook(e, base+"/pipelines/plain/hooks", body, good),
		"unknown ref":        hook(e, base+"/pipelines/hooked/hooks?ref=no-such-branch", body, good),
	}
	// missing Secret
	if w := e.do("DELETE", base+"/secrets/HOOK_SECRET", nil, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	cases["missing secret"] = hook(e, base+"/pipelines/hooked/hooks", body, good)
	var first hookResp
	for name, r := range cases {
		if r.code != 404 {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
		if first.body == "" {
			first = r
		} else if r != first {
			t.Errorf("%s answers differently from the others: %q vs %q", name, r.body, first.body)
		}
	}
	// Pipelines switched off and archived Repositories are 404 as well
	e2, base2, ck2, csrf2 := hookEnv(t, ".clawhammer/pipelines/hooked.yaml", hookYAML)
	if w := e2.do("PUT", base2+"/features", map[string]any{"pipelines": false}, ck2, csrf2); w.Code >= 300 {
		t.Fatal(w.Code, w.Body.String())
	}
	if r := hook(e2, base2+"/pipelines/hooked/hooks", body, good); r.code != 404 {
		t.Fatalf("feature off: %d", r.code)
	}
	e3, base3, _, _ := hookEnv(t, ".clawhammer/pipelines/hooked.yaml", hookYAML)
	if _, err := e3.dep.Store.DB.ExecContext(context.Background(), `UPDATE repos SET is_archived = 1`); err != nil {
		t.Fatal(err)
	}
	if r := hook(e3, base3+"/pipelines/hooked/hooks", body, good); r.code != 404 {
		t.Fatalf("archived: %d", r.code)
	}
}

func TestWebhookPrivateRepositoryHidesBadSignatures(t *testing.T) {
	e, base, _, _ := hookEnv(t, ".clawhammer/pipelines/hooked.yaml", hookYAML)
	if _, err := e.dep.Store.DB.ExecContext(context.Background(), `UPDATE repos SET visibility = 'private'`); err != nil {
		t.Fatal(err)
	}
	body := []byte("{}")
	if r := hook(e, base+"/pipelines/hooked/hooks", body, map[string]string{"X-Clawhammer-Signature": sign("bad", body)}); r.code != 404 {
		t.Fatalf("a bad signature must not reveal a private Repository: %d", r.code)
	}
	if r := hook(e, base+"/pipelines/hooked/hooks", body, map[string]string{"X-Clawhammer-Signature": sign("whsec-0123456789", body)}); r.code != 202 {
		t.Fatalf("a valid signature works for a private Repository: %d %s", r.code, r.body)
	}
}

func TestWebhookSizeLimitIdempotencyAndRateLimit(t *testing.T) {
	e, base, _, _ := hookEnv(t, ".clawhammer/pipelines/hooked.yaml", hookYAML)
	url := base + "/pipelines/hooked/hooks"
	e.dep.MaxHookBody = 64
	big := bytes.Repeat([]byte("x"), 200)
	if r := hook(e, url, big, map[string]string{"X-Clawhammer-Signature": sign("whsec-0123456789", big)}); r.code != 413 {
		t.Fatalf("%d %s", r.code, r.body)
	}
	body := []byte("{}")
	h := map[string]string{"X-Clawhammer-Signature": sign("whsec-0123456789", body), "X-Clawhammer-Delivery": "abc-123"}
	r1, r2 := hook(e, url, body, h), hook(e, url, body, h)
	if r1.code != 202 || r2.code != 202 || r1.body != r2.body {
		t.Fatalf("a repeated delivery id returns the same Run: %v %v", r1, r2)
	}
	q := e.dep.Store.Q()
	repo, _ := q.RepoByPath(context.Background(), "sarah", "site")
	if runs, _ := q.ListRuns(context.Background(), store.RunFilter{RepoID: repo.ID}); len(runs) != 1 {
		t.Fatalf("%d runs", len(runs))
	}
	// 30 burst per (Repository, Pipeline): refused requests count too, so they cannot be used to probe
	var limited int
	for i := 0; i < 40; i++ {
		if r := hook(e, url, body, map[string]string{"X-Clawhammer-Signature": "sha256=00"}); r.code == 429 {
			limited++
		}
	}
	if limited < 8 {
		t.Fatalf("expected the token bucket to refuse requests after the burst, got %d", limited)
	}
}
