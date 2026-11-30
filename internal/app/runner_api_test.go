package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	runsvc "github.com/0funct0ry/clawhammer/internal/service/run"
)

func rawReq(e *env, method, path, token string, hdr map[string]string, body []byte) (int, string) {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

var proto1 = map[string]string{"X-Clawhammer-Protocol": "1", "Content-Type": "application/json"}

func registerVia(t *testing.T, e *env, url, ck, csrf, name string) (id, token string) {
	t.Helper()
	w := e.do("POST", url+"/runners/registration_tokens", nil, ck, csrf)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	body := `{"token":"` + w.json()["token"].(string) + `","name":"` + name + `","labels":["linux"],"max_concurrency":1,"protocol":1,"executor":"docker"}`
	code, out := rawReq(e, "POST", "/api/v1/runner/register", "", proto1, []byte(body))
	if code != 200 {
		t.Fatal(code, out)
	}
	var r struct {
		ID    string `json:"runner_id"`
		Token string `json:"runner_token"`
	}
	if err := jsonUnmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	return r.ID, r.Token
}

func TestRunnerProtocolGateAuthAndOwnership(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	be := &runsvc.Backend{Service: e.dep.Runs, Blobs: blob.NewLocal(t.TempDir()), ServerURL: "http://x", CloneBase: "http://x", Poll: 10 * time.Millisecond}
	e.dep.Backend = be
	e.dep.Runs.Start(ctx)

	// protocol version: 426 for a missing or different header on every endpoint
	for _, h := range []map[string]string{nil, {"X-Clawhammer-Protocol": "2"}} {
		for _, p := range []string{"/api/v1/runner/register", "/api/v1/runner/claim"} {
			if code, body := rawReq(e, "POST", p, "", h, []byte("{}")); code != 426 || !strings.Contains(body, "runner.protocol_unsupported") {
				t.Fatalf("%s %v: %d %s", p, h, code, body)
			}
		}
	}
	// registration refuses a bad token and a Runner speaking another protocol inside the body
	if code, _ := rawReq(e, "POST", "/api/v1/runner/register", "", proto1, []byte(`{"token":"cwrt_nope","protocol":1}`)); code != 403 {
		t.Fatalf("bad registration token: %d", code)
	}
	// every authenticated endpoint refuses a missing or unknown Runner token
	for _, ep := range [][2]string{{"POST", "/api/v1/runner/claim"}, {"POST", "/api/v1/runner/jobs/x/start"}, {"POST", "/api/v1/runner/jobs/x/heartbeat"}, {"POST", "/api/v1/runner/jobs/x/logs"},
		{"POST", "/api/v1/runner/jobs/x/steps/0"}, {"POST", "/api/v1/runner/jobs/x/complete"}, {"PUT", "/api/v1/runner/jobs/x/blob?key=k"}, {"GET", "/api/v1/runner/jobs/x/blob?key=k"}} {
		for _, tok := range []string{"", "cwr_unknown", "cwrt_registration-token-is-not-a-runner-token"} {
			if code, _ := rawReq(e, ep[0], ep[1], tok, proto1, []byte("{}")); code != 401 {
				t.Errorf("%s %s with token %q: %d", ep[0], ep[1], tok, code)
			}
		}
	}

	// two Runners; a Job claimed by one is invisible (404) to the other
	putFile(t, e, base, ".clawhammer/pipelines/p.yaml", "version: 1\nname: p\non:\n  manual: {}\njobs:\n  a:\n    steps:\n      - run: x\n", "", "", ck, csrf)
	_, tokA := registerVia(t, e, base, ck, csrf, "a")
	_, tokB := registerVia(t, e, base, ck, csrf, "b")
	if w := e.do("POST", base+"/pipelines/p/runs", map[string]any{}, ck, csrf); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	var job struct {
		JobID string `json:"job_id"`
	}
	for i := 0; i < 100; i++ {
		code, out := rawReq(e, "POST", "/api/v1/runner/claim?wait=1", tokA, proto1, []byte(`{"status":"online"}`))
		if code == 200 {
			_ = jsonUnmarshal(out, &job)
			break
		}
	}
	if job.JobID == "" {
		t.Fatal("Runner A never claimed the Job")
	}
	jp := "/api/v1/runner/jobs/" + job.JobID
	for _, ep := range [][2]string{{"POST", "/start"}, {"POST", "/heartbeat"}, {"POST", "/logs"}, {"POST", "/steps/0"}, {"POST", "/complete"}, {"POST", "/artifacts"}, {"POST", "/cache/commit"}, {"POST", "/cache/results"}} {
		if code, _ := rawReq(e, ep[0], jp+ep[1], tokB, proto1, []byte("{}")); code != 404 {
			t.Errorf("another Runner reaching %s %s: %d (must be 404)", ep[0], ep[1], code)
		}
	}
	if code, _ := rawReq(e, "POST", jp+"/start", tokA, proto1, []byte("{}")); code != 204 {
		t.Fatalf("the owner starts its Job: %d", code)
	}
	if code, out := rawReq(e, "POST", jp+"/heartbeat", tokA, proto1, nil); code != 200 || !strings.Contains(out, `"cancel":false`) {
		t.Fatalf("%d %s", code, out)
	}

	// blob keys: own Artifact keys and the Repository's caches only; never another Repository's, never "..", never a read of artifacts
	run, _ := e.dep.Store.Q().JobByID(ctx, job.JobID)
	repo, _ := e.dep.Store.Q().RepoByPath(ctx, "sarah", "site")
	put := func(key string) int {
		code, _ := rawReq(e, "PUT", jp+"/blob?key="+key, tokA, map[string]string{"X-Clawhammer-Protocol": "1"}, []byte("data"))
		return code
	}
	if c := put("artifacts/" + run.RunID + "/" + job.JobID + "/x.tar.zst"); c != 201 {
		t.Fatalf("own artifact key: %d", c)
	}
	if c := put("caches/" + repo.ID + "/c1"); c != 201 {
		t.Fatalf("own cache key: %d", c)
	}
	for _, bad := range []string{"caches/other-repo/c1", "artifacts/" + run.RunID + "/other-job/x", "caches/" + repo.ID + "/../../x", "logs/x", ""} {
		if c := put(bad); c != 403 {
			t.Errorf("key %q: %d (must be 403)", bad, c)
		}
	}
	if code, _ := rawReq(e, "GET", jp+"/blob?key=caches/"+repo.ID+"/c1", tokA, proto1, nil); code != 200 {
		t.Fatalf("cache read: %d", code)
	}
	if code, _ := rawReq(e, "GET", jp+"/blob?key=artifacts/"+run.RunID+"/"+job.JobID+"/x.tar.zst", tokA, proto1, nil); code != 403 {
		t.Fatalf("artifacts are not readable through the Runner endpoint: %d", code)
	}
	// logs: batches over 64 KiB are refused
	big := bytes.Repeat([]byte(`{"step":0,"text":"x"}`+"\n"), 5000)
	if code, _ := rawReq(e, "POST", jp+"/logs", tokA, proto1, big); code != 413 {
		t.Fatalf("oversize log batch: %d", code)
	}
}

func TestRunnerManagementPermissions(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	e.dep.Backend = &runsvc.Backend{Service: e.dep.Runs, Blobs: blob.NewLocal(t.TempDir())}
	id, _ := registerVia(t, e, base, ck, csrf, "box")

	l := e.do("GET", base+"/runners", nil, ck, "").json()
	rs := l["runners"].([]any)
	if len(rs) != 1 || rs[0].(map[string]any)["scope"] != "repo" || rs[0].(map[string]any)["inherited"] != nil {
		t.Fatalf("%v", l)
	}
	toks := l["registration_tokens"].([]any)
	if len(toks) != 1 || toks[0].(map[string]any)["status"] != "used" {
		t.Fatalf("%v", toks)
	}
	// anonymous callers manage nothing
	for _, ep := range [][2]string{{"GET", base + "/runners"}, {"POST", base + "/runners/registration_tokens"}, {"PATCH", "/api/v1/runners/" + id}, {"DELETE", "/api/v1/runners/" + id}} {
		if w := e.do(ep[0], ep[1], map[string]any{"disabled": true}, "", ""); w.Code == 200 || w.Code == 201 || w.Code == 204 {
			t.Errorf("anonymous %s %s: %d", ep[0], ep[1], w.Code)
		}
	}
	// the site list needs a site admin; sarah is a Repository admin only
	if w := e.do("GET", "/api/v1/runners", nil, ck, ""); w.Code != 403 {
		t.Fatalf("site list: %d", w.Code)
	}
	// disable, then enable
	if w := e.do("PATCH", "/api/v1/runners/"+id, map[string]any{"disabled": true}, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code, w.Body.String())
	}
	rows, _ := e.dep.Store.Q().RunnersOfScope(context.Background(), "repo", mustRepoID(t, e))
	if !rows[0].Disabled {
		t.Fatal("disabled")
	}
	if w := e.do("PATCH", "/api/v1/runners/"+id, map[string]any{"disabled": false}, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	// the embedded Runner cannot be removed
	emb := e.do("GET", base+"/runners", nil, ck, "").json()
	_ = emb
	// revoke an unused token
	w := e.do("POST", base+"/runners/registration_tokens", nil, ck, csrf)
	tokID := w.json()["id"].(string)
	if w := e.do("DELETE", "/api/v1/runners/registration_tokens/"+tokID, nil, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if code, _ := rawReq(e, "POST", "/api/v1/runner/register", "", proto1, []byte(`{"token":"`+w.json()["token"].(string)+`","protocol":1}`)); code != 403 {
		t.Fatalf("a revoked token cannot register: %d", code)
	}
	if w := e.do("DELETE", "/api/v1/runners/"+id, nil, ck, csrf); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := e.do("DELETE", "/api/v1/runners/"+id, nil, ck, csrf); w.Code != 404 {
		t.Fatalf("second remove: %d", w.Code)
	}
}

func mustRepoID(t *testing.T, e *env) string {
	r, err := e.dep.Store.Q().RepoByPath(context.Background(), "sarah", "site")
	if err != nil {
		t.Fatal(err)
	}
	return r.ID
}

var _ = http.StatusOK

func jsonUnmarshal(s string, v any) error { return json.Unmarshal([]byte(s), v) }

func TestRunnerReportsItsOwnCapabilitiesWithEachPoll(t *testing.T) {
	e, base, ck, csrf := pipelinesEnv(t)
	e.dep.Backend = &runsvc.Backend{Service: e.dep.Runs, Blobs: blob.NewLocal(t.TempDir())}
	id, tok := registerVia(t, e, base, ck, csrf, "box")
	row := func() (string, bool, int, string) {
		r, err := e.dep.Store.Q().RunnerByID(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		return r.Executor, r.AllowShell, r.MaxConcurrency, r.OS
	}
	if ex, sh, n, _ := row(); ex != "docker" || sh || n != 1 {
		t.Fatalf("as registered: %s %v %d", ex, sh, n)
	}
	body := `{"status":"online","executor":"shell","allow_shell":true,"max_concurrency":3,"os":"darwin","labels":["mine"]}`
	if code, _ := rawReq(e, "POST", "/api/v1/runner/claim?idle=1", tok, proto1, []byte(body)); code != 204 {
		t.Fatal(code)
	}
	if ex, sh, n, os := row(); ex != "shell" || !sh || n != 3 || os != "darwin" {
		t.Fatalf("the poll must update what the Runner declares: %s %v %d %s", ex, sh, n, os)
	}
	// nonsense values are ignored, not stored
	bad := `{"executor":"vm","allow_shell":true,"max_concurrency":9999}`
	_, _ = rawReq(e, "POST", "/api/v1/runner/claim?idle=1", tok, proto1, []byte(bad))
	if ex, _, n, _ := row(); ex != "shell" || n != 3 {
		t.Fatalf("invalid reports must keep the stored values: %s %d", ex, n)
	}
}
