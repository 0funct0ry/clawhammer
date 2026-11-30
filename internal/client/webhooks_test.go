package client

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// golden compares got with testdata/<name>.golden (UPDATE_GOLDEN=1 rewrites it).
func golden(t *testing.T, name, got string) {
	t.Helper()
	p := filepath.Join("testdata", name+".golden")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(p)
	if err != nil || string(want) != got {
		t.Errorf("%s differs from its golden file:\n%s", name, got)
	}
}

const hookJSON = `{"id":"h1","name":"ci","url":"https://example.com/h","format":"slack","content_type":"json","secret_set":true,"events":["issue.*"],"branch_filter":[],"active":true,"consecutive_failures":0,"disabled_reason":""}`

func TestWebhookListJSONGoldenAndJQ(t *testing.T) {
	fakeServer(t, map[string]http.HandlerFunc{"GET /api/v1/repos/acme/atlas/webhooks": js(`{"items":[` + hookJSON + `],"next_cursor":""}`)})
	var b bytes.Buffer
	if err := HookList(context.Background(), "", HookScope{Repo: "acme/atlas"}, &b, output.Options{JSON: true}); err != nil {
		t.Fatal(err)
	}
	golden(t, "webhook_list_json", b.String())
	b.Reset()
	if err := HookList(context.Background(), "", HookScope{Repo: "acme/atlas"}, &b, output.Options{JQ: `.items[] | select(.active) | .id`}); err != nil || b.String() != "h1\n" {
		t.Fatalf("%q %v", b.String(), err)
	}
	b.Reset()
	_ = HookList(context.Background(), "", HookScope{Repo: "acme/atlas"}, &b, output.Options{})
	golden(t, "webhook_list_table", b.String())
}

func TestWebhookViewAndOrgScope(t *testing.T) {
	fakeServer(t, map[string]http.HandlerFunc{"GET /api/v1/orgs/acme/webhooks/h1": js(hookJSON)})
	var b bytes.Buffer
	if err := HookView(context.Background(), "", HookScope{Org: "acme"}, "h1", &b, output.Options{JSON: true}); err != nil {
		t.Fatal(err)
	}
	golden(t, "webhook_view_json", b.String())
	if strings.Contains(b.String(), "secret\"") {
		t.Fatal("no secret field may be printed")
	}
}

func TestHookScopeValidation(t *testing.T) {
	for _, sc := range []HookScope{{}, {Repo: "a/b", Org: "x"}, {Repo: "nope"}} {
		if _, err := sc.base(); err == nil {
			t.Errorf("%+v must be refused", sc)
		}
	}
}

func TestWebhookEditKeepsStoredFieldsAndReenables(t *testing.T) {
	var patched map[string]any
	fakeServer(t, map[string]http.HandlerFunc{
		"GET /api/v1/repos/acme/atlas/webhooks/h1": js(hookJSON),
		"PATCH /api/v1/repos/acme/atlas/webhooks/h1": func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&patched)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(hookJSON))
		},
	})
	on := true
	var b bytes.Buffer
	if err := HookEdit(context.Background(), "", HookScope{Repo: "acme/atlas"}, "h1", HookInput{Active: &on}, &b, output.Options{}); err != nil {
		t.Fatal(err)
	}
	if patched["url"] != "https://example.com/h" || patched["format"] != "slack" || patched["active"] != true {
		t.Fatalf("%v", patched)
	}
	if _, has := patched["secret"]; has {
		t.Fatal("an unchanged secret must not be resent")
	}
}

func TestWebhookTestFailureExits(t *testing.T) {
	fakeServer(t, map[string]http.HandlerFunc{"POST /api/v1/repos/acme/atlas/webhooks/h1/tests": js(`{"id":"d1","status":"failed","response_status":500,"latency_ms":3,"error":""}`)})
	var b bytes.Buffer
	if err := HookTest(context.Background(), "", HookScope{Repo: "acme/atlas"}, "h1", &b, output.Options{}); err == nil {
		t.Fatal("a failed ping must be an error")
	}
	if !strings.Contains(b.String(), "HTTP 500") {
		t.Fatal(b.String())
	}
}

func TestReadSecret(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s")
	_ = os.WriteFile(f, []byte("s3cret\n"), 0o600)
	if s, err := ReadSecret(f, nil); err != nil || s != "s3cret" {
		t.Fatal(s, err)
	}
	if s, err := ReadSecret("", strings.NewReader("piped\r\n")); err != nil || s != "piped" {
		t.Fatal(s, err)
	}
	if _, err := ReadSecret(filepath.Join(t.TempDir(), "missing"), nil); err == nil {
		t.Fatal("missing file")
	}
}

func TestNotificationListJSONGolden(t *testing.T) {
	fakeServer(t, map[string]http.HandlerFunc{"GET /api/v1/user/notifications": js(`{"items":[{"id":"n1","repo":"a/b","subject_ref":"a/b#1","reason":"mention","title":"Bug","url":"/a/b/issues/1","state":"unread","pinned":false,"updated_at":"2026-01-01T00:00:00Z"}],"next_cursor":""}`)})
	var b bytes.Buffer
	if err := NotificationList(context.Background(), "", "", "", "", 0, &b, output.Options{JSON: true}); err != nil {
		t.Fatal(err)
	}
	golden(t, "notification_list_json", b.String())
}
