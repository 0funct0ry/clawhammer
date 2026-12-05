package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/cliexit"
	"github.com/0funct0ry/clawhammer/internal/output"
)

// fakeServer serves just enough of the Run API; the handler map is keyed "METHOD path".
func fakeServer(t *testing.T, h map[string]http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f, ok := h[r.Method+" "+r.URL.Path]; ok {
			f(w, r)
			return
		}
		w.WriteHeader(404)
		fmt.Fprint(w, `{"detail":"no such route `+r.URL.Path+`"}`)
	}))
	t.Cleanup(srv.Close)
	hosts := filepath.Join(t.TempDir(), "hosts.toml")
	if err := os.WriteFile(hosts, []byte(fmt.Sprintf("default = %q\n[hosts.%q]\ntoken = \"tok\"\n", srv.URL, srv.URL)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAWHAMMER_HOSTS", hosts)
	return srv.URL
}

func js(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			w.WriteHeader(201)
		}
		fmt.Fprint(w, body)
	}
}

const runDoc = `{"number":7,"pipeline":"ci","pipeline_name":"CI","title":"Fix tests","trigger":"push","ref":"refs/heads/main","sha":"abcdef1234","status":"completed","conclusion":"failure",
"started_at":"2026-01-01T00:00:00Z","completed_at":"2026-01-01T00:02:05Z","jobs":[{"id":"J1","key":"build","instance_id":"build","name":"build","status":"completed","conclusion":"success"},
{"id":"J2","key":"test","instance_id":"test[a]","name":"test (a)","status":"completed","conclusion":"failure","reason":"exit 1"},{"id":"J3","key":"test","instance_id":"test[b]","name":"test (b)","status":"completed","conclusion":"success"}]}`

func TestRunListQueryAndTable(t *testing.T) {
	var got string
	fakeServer(t, map[string]http.HandlerFunc{"GET /api/v1/repos/o/r/runs": func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.RawQuery
		fmt.Fprint(w, `{"runs":[`+runDoc+`]}`)
	}})
	var out bytes.Buffer
	if err := RunList(context.Background(), "", "o/r", "ci", "main", "failure", 5, &out, output.Options{}); err != nil {
		t.Fatal(err)
	}
	if got != "conclusion=failure&limit=5&pipeline=ci&ref=refs%2Fheads%2Fmain" {
		t.Fatalf("query %q", got)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.HasPrefix(strings.Join(strings.Fields(lines[0]), " "), "RUN STATUS PIPELINE TITLE REF TRIGGER DURATION") ||
		strings.Join(strings.Fields(lines[1]), " ") != "#7 failure ci Fix tests main push 2m05s" {
		t.Fatalf("%q", out.String())
	}
	out.Reset()
	if err := RunList(context.Background(), "", "o/r", "", "", "running", 0, &out, output.Options{JSON: true}); err != nil || !strings.Contains(out.String(), `"number": 7`) {
		t.Fatalf("%v %q", err, out.String())
	}
	if got != "status=running" {
		t.Fatalf("status mapping: %q", got)
	}
}

func TestRunView(t *testing.T) {
	fakeServer(t, map[string]http.HandlerFunc{"GET /api/v1/repos/o/r/runs/7": js(runDoc)})
	var out bytes.Buffer
	if err := RunView(context.Background(), "", "o/r", 7, &out, output.Options{}); err != nil {
		t.Fatal(err)
	}
	want := []string{"CI #7: Fix tests", "Status:  failure", "Trigger: push on main at abcdef1", "Duration: 2m05s", "test (a)", "failure", "exit 1"}
	for _, w := range want {
		if !strings.Contains(out.String(), w) {
			t.Errorf("missing %q in:\n%s", w, out.String())
		}
	}
}

func TestRunLogsAllJobsAndOneJob(t *testing.T) {
	fakeServer(t, map[string]http.HandlerFunc{
		"GET /api/v1/repos/o/r/runs/7": js(runDoc),
		"GET /api/v1/jobs/J1/logs.txt": func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "##[group]step\nbuild ok\n") },
		"GET /api/v1/jobs/J2/logs.txt": func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "##[group]step\nFAIL\n") },
		"GET /api/v1/jobs/J3/logs.txt": func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "##[group]step\nok\n") },
	})
	var out bytes.Buffer
	if err := RunLogs(context.Background(), "", "o/r", 7, "", false, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "=== build (success) ===") || !strings.Contains(out.String(), "=== test (a) (failure) ===") || !strings.Contains(out.String(), "FAIL") {
		t.Fatalf("%q", out.String())
	}
	out.Reset()
	if err := RunLogs(context.Background(), "", "o/r", 7, "build", false, &out); err != nil || out.String() != "##[group]step\nbuild ok\n" {
		t.Fatalf("%v %q", err, out.String())
	}
	err := RunLogs(context.Background(), "", "o/r", 7, "nope", false, &out)
	if err == nil || !strings.Contains(err.Error(), "Jobs: build, test, test") {
		t.Fatalf("%v", err)
	}
	if err := RunLogs(context.Background(), "", "o/r", 7, "test", true, &out); err == nil || !strings.Contains(err.Error(), "one Job") {
		t.Fatalf("following several Jobs must be refused: %v", err)
	}
}

func sse(w http.ResponseWriter, events ...string) {
	w.Header().Set("Content-Type", "text/event-stream")
	for _, e := range events {
		fmt.Fprint(w, e+"\n\n")
	}
	w.(http.Flusher).Flush()
}

func line(n int, text string) string {
	b, _ := json.Marshal(map[string]any{"n": n, "text": text})
	return fmt.Sprintf("id: %d\nevent: line\ndata: %s", n, b)
}

func TestFollowResumesWithLastEventIDAndStripsANSI(t *testing.T) {
	var conns atomic.Int32
	var seen []string
	fakeServer(t, map[string]http.HandlerFunc{
		"GET /api/v1/repos/o/r/runs/7": js(`{"number":7,"jobs":[{"id":"J1","key":"build","instance_id":"build","status":"running"}]}`),
		"GET /api/v1/jobs/J1/logs": func(w http.ResponseWriter, r *http.Request) {
			seen = append(seen, r.Header.Get("Last-Event-ID"))
			if conns.Add(1) == 1 { // first connection drops after two lines
				sse(w, line(1, "one"), line(2, "\x1b[31mtwo\x1b[0m"))
				return
			}
			sse(w, line(2, "two"), line(3, "three"), "event: end\ndata: {\"status\":\"completed\",\"conclusion\":\"success\"}")
		},
	})
	var out bytes.Buffer
	if err := RunLogs(context.Background(), "", "o/r", 7, "build", true, &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "one\ntwo\nthree\n" {
		t.Fatalf("no gaps or duplicates, ANSI stripped off a terminal: %q", out.String())
	}
	if len(seen) != 2 || seen[0] != "" || seen[1] != "2" {
		t.Fatalf("reconnect must send Last-Event-ID: %v", seen)
	}
}

func TestFollowAnnouncesNewAttemptAndDoesNotRetryAPIErrors(t *testing.T) {
	fakeServer(t, map[string]http.HandlerFunc{
		"GET /api/v1/repos/o/r/runs/7": js(`{"number":7,"jobs":[{"id":"J1","key":"build","instance_id":"build","status":"running"}]}`),
		"GET /api/v1/jobs/J1/logs": func(w http.ResponseWriter, r *http.Request) {
			sse(w, line(1, "a"), "event: attempt\ndata: {\"attempt\":2}", line(1, "b"), "event: end\ndata: {}")
		},
	})
	var out bytes.Buffer
	if err := RunLogs(context.Background(), "", "o/r", 7, "", true, &out); err != nil || out.String() != "a\n--- Job restarted (new attempt) ---\nb\n" {
		t.Fatalf("%v %q", err, out.String())
	}
	fakeServer(t, map[string]http.HandlerFunc{
		"GET /api/v1/repos/o/r/runs/7": js(`{"number":7,"jobs":[{"id":"J1","key":"build","instance_id":"build","status":"running"}]}`),
		"GET /api/v1/jobs/J1/logs": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(404)
			fmt.Fprint(w, `{"detail":"job not found"}`)
		},
	})
	var ae *APIError
	if err := RunLogs(context.Background(), "", "o/r", 7, "", true, &out); !errors.As(err, &ae) || ae.Status != 404 {
		t.Fatalf("%v", err)
	}
}

func TestTriggerSendsInputsAndWaitExitCodes(t *testing.T) {
	var body string
	status := "success"
	var polls atomic.Int32
	fakeServer(t, map[string]http.HandlerFunc{
		"POST /api/v1/repos/o/r/pipelines/release/runs": func(w http.ResponseWriter, r *http.Request) {
			b := new(bytes.Buffer)
			_, _ = b.ReadFrom(r.Body)
			body = b.String()
			w.WriteHeader(201)
			fmt.Fprint(w, `{"number":9,"pipeline":"release","status":"queued"}`)
		},
		"GET /api/v1/repos/o/r/runs/9": func(w http.ResponseWriter, r *http.Request) {
			if polls.Add(1) < 2 {
				fmt.Fprint(w, `{"number":9,"status":"running"}`)
				return
			}
			fmt.Fprintf(w, `{"number":9,"status":"completed","conclusion":%q}`, status)
		},
	})
	waitPoll = 5 * time.Millisecond
	var out bytes.Buffer
	if err := RunTrigger(context.Background(), "", "o/r", "release", "v1", []string{"version=1.2", "dry=true"}, false, &out, output.Options{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, `"ref":"v1"`) || !strings.Contains(body, `"version":"1.2"`) || !strings.Contains(out.String(), "Started Run #9") {
		t.Fatalf("%s | %s", body, out.String())
	}
	if err := RunTrigger(context.Background(), "", "o/r", "release", "", []string{"novalue"}, false, &out, output.Options{}); err == nil {
		t.Fatal("malformed input must be refused")
	}
	// --wait: success exits 0, failure exits 1
	polls.Store(0)
	if err := RunTrigger(context.Background(), "", "o/r", "release", "", nil, true, &out, output.Options{}); err != nil {
		t.Fatalf("green run: %v", err)
	}
	polls.Store(0)
	status = "failure"
	var ce *cliexit.Error
	if err := RunTrigger(context.Background(), "", "o/r", "release", "", nil, true, &out, output.Options{}); !errors.As(err, &ce) || ce.Code != 1 {
		t.Fatalf("red run must exit 1: %v", err)
	}
	if !strings.Contains(out.String(), "Run #9 failure") {
		t.Fatal(out.String())
	}
}

func TestCancelRerunApprove(t *testing.T) {
	var rerun string
	fakeServer(t, map[string]http.HandlerFunc{
		"POST /api/v1/repos/o/r/runs/4/cancel":  js(`{"number":4,"status":"completed","conclusion":"cancelled"}`),
		"POST /api/v1/repos/o/r/runs/4/approve": js(`{"number":4,"status":"queued"}`),
		"POST /api/v1/repos/o/r/runs/4/rerun": func(w http.ResponseWriter, r *http.Request) {
			b := new(bytes.Buffer)
			_, _ = b.ReadFrom(r.Body)
			rerun = b.String()
			w.WriteHeader(201)
			fmt.Fprint(w, `{"number":5,"status":"queued"}`)
		},
	})
	var out bytes.Buffer
	ctx := context.Background()
	if err := RunCancel(ctx, "", "o/r", 4, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "Run #4: cancelled") {
		t.Fatalf("%v %q", err, out.String())
	}
	out.Reset()
	if err := RunApprove(ctx, "", "o/r", 4, &out, output.Options{}); err != nil || !strings.Contains(out.String(), "Run #4 approved") {
		t.Fatalf("%v %q", err, out.String())
	}
	out.Reset()
	if err := RunRerun(ctx, "", "o/r", 4, true, &out, output.Options{}); err != nil || rerun != `{"failed_only":true}`+"\n" && rerun != `{"failed_only":true}` || !strings.Contains(out.String(), "Started Run #5 (re-run of #4)") {
		t.Fatalf("%v %q %q", err, rerun, out.String())
	}
	err := RunCancel(ctx, "", "o/r", 99, &out, output.Options{})
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 404 {
		t.Fatalf("%v", err)
	}
}

func TestStripANSIAndRefName(t *testing.T) {
	if StripANSI("\x1b[1;32mok\x1b[0m \x1b]0;t\x07x") != "ok x" {
		t.Fatal("strip")
	}
	for in, want := range map[string]string{"refs/heads/main": "main", "refs/tags/v1": "v1", "refs/pull/7/head": "#7"} {
		if refName(in) != want {
			t.Errorf("%s → %s", in, refName(in))
		}
	}
}
