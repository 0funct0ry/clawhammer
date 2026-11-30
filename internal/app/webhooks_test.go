package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/service/webhook"
)

func TestWebhooksEndToEnd(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	mira, mcsrf := e.signInAs(boss, bcsrf, "mira")
	if r := e.do("POST", "/api/v1/repos", map[string]any{"name": "atlas", "visibility": "public"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	var mu sync.Mutex
	var got []http.Header
	var types []string
	recv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, r.Header.Clone())
		types = append(types, r.Header.Get("X-Clawhammer-Event"))
		mu.Unlock()
		w.WriteHeader(200)
	}))
	defer recv.Close()
	base := "/api/v1/repos/boss/atlas/webhooks"

	// SSRF guard refuses a loopback destination by default, naming the address.
	r := e.do("POST", base, map[string]any{"url": recv.URL}, boss, bcsrf)
	if r.Code != 400 && r.Code != 422 || !strings.Contains(r.Body.String(), "webhook.url.private") || !strings.Contains(r.Body.String(), "127.0.0.1") {
		t.Fatalf("expected webhook.url.private: %d %s", r.Code, r.Body.String())
	}
	e.dep.Webhooks.Guard.AllowPrivate = true

	// Only admins manage Webhooks.
	if r := e.do("GET", base, nil, mira, mcsrf); r.Code != 403 {
		t.Fatalf("non-admin: %d", r.Code)
	}
	r = e.do("POST", base, map[string]any{"name": "ci", "url": recv.URL, "secret": "s3cret", "events": []string{"issue.*", "webhook.ping"}}, boss, bcsrf)
	if r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	if strings.Contains(r.Body.String(), "s3cret") || r.json()["secret_set"] != true {
		t.Fatalf("secret must never be echoed: %s", r.Body.String())
	}
	id := r.json()["id"].(string)
	if l := e.do("GET", base, nil, boss, bcsrf); strings.Contains(l.Body.String(), "s3cret") {
		t.Fatal("secret leaked in list")
	}

	// Test delivery is synchronous and signed.
	r = e.do("POST", base+"/"+id+"/tests", nil, boss, bcsrf)
	if r.Code != 201 || r.json()["status"] != "success" {
		t.Fatal(r.Code, r.Body.String())
	}
	mu.Lock()
	sig := got[0].Get("X-Clawhammer-Signature")
	mu.Unlock()
	if !strings.HasPrefix(sig, "sha256=") {
		t.Fatalf("signature header: %q", sig)
	}

	// A real event flows: bus -> consumer -> delivery worker.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.dep.Store.SetEventHook(e.dep.Bus.Kick)
	go func() { _ = e.dep.Bus.Run(ctx) }()
	time.Sleep(50 * time.Millisecond)
	e.dep.Webhooks.Start(ctx)
	if r := e.do("POST", "/api/v1/repos/boss/atlas/issues", map[string]any{"title": "Hello"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		seen := strings.Join(types, ",")
		mu.Unlock()
		if strings.Contains(seen, "issue.opened") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("issue.opened never delivered; saw %q", seen)
		}
		time.Sleep(50 * time.Millisecond)
	}
	// repo.* events do not match the filter.
	mu.Lock()
	for _, ty := range types {
		if strings.HasPrefix(ty, "repo.") || ty == "push" {
			t.Fatalf("filter leaked %s", ty)
		}
	}
	mu.Unlock()

	// Delivery log and Redeliver.
	var did string
	for i := 0; i < 50 && did == ""; i++ {
		l := e.do("GET", base+"/"+id+"/deliveries", nil, boss, bcsrf).json()["items"].([]any)
		for _, it := range l {
			m := it.(map[string]any)
			if m["event_type"] == "issue.opened" && m["status"] == "success" {
				did = m["id"].(string)
			}
		}
		if did == "" {
			time.Sleep(50 * time.Millisecond)
		}
	}
	if did == "" {
		t.Fatal("no successful issue.opened delivery in the log")
	}
	d := e.do("GET", base+"/"+id+"/deliveries/"+did, nil, boss, bcsrf).json()
	if d["request_body"] == "" || strings.Contains(e.do("GET", base+"/"+id+"/deliveries/"+did, nil, boss, bcsrf).Body.String(), "s3cret") {
		t.Fatal("delivery detail missing body or leaking secret")
	}
	rd := e.do("POST", base+"/"+id+"/deliveries/"+did+"/redeliver", nil, boss, bcsrf)
	if rd.Code != 201 || rd.json()["redelivery_of"] != did {
		t.Fatal(rd.Code, rd.Body.String())
	}

	// Edit, then delete.
	if r := e.do("PATCH", base+"/"+id, map[string]any{"url": recv.URL, "active": false}, boss, bcsrf); r.Code != 200 || r.json()["active"] != false {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("DELETE", base+"/"+id, nil, boss, bcsrf); r.Code != 204 {
		t.Fatal(r.Code)
	}
	_ = webhook.Sign
}
