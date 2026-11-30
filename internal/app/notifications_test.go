package app

import (
	"context"
	"testing"
	"time"
)

func TestNotificationsFlow(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	mira, mcsrf := e.signInAs(boss, bcsrf, "mira")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.dep.Store.SetEventHook(e.dep.Bus.Kick)
	go func() { _ = e.dep.Bus.Run(ctx) }()
	time.Sleep(50 * time.Millisecond)
	e.dep.Notify.Start(ctx)
	for name, vis := range map[string]string{"atlas": "public", "vault": "private"} {
		if r := e.do("POST", "/api/v1/repos", map[string]any{"name": name, "visibility": vis}, boss, bcsrf); r.Code != 201 {
			t.Fatal(r.Code, r.Body.String())
		}
	}
	count := func(cookie string) int {
		return int(e.do("GET", "/api/v1/user/notifications/count", nil, cookie, "").json()["unread"].(float64))
	}
	waitCount := func(cookie string, want int) {
		t.Helper()
		for i := 0; i < 100; i++ {
			if count(cookie) == want {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("unread count: got %d want %d", count(cookie), want)
	}
	list := func(cookie, q string) []any {
		return e.do("GET", "/api/v1/user/notifications?"+q, nil, cookie, "").json()["items"].([]any)
	}

	// A mention in a new Issue notifies mira with reason mention; the author is not notified of their own action.
	if r := e.do("POST", "/api/v1/repos/boss/atlas/issues", map[string]any{"title": "Bug", "body": "hi @mira, see `@bob` here"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	waitCount(mira, 1)
	if count(boss) != 0 {
		t.Fatal("actor must not be notified about their own action")
	}
	items := list(mira, "state=unread")
	if items[0].(map[string]any)["reason"] != "mention" || items[0].(map[string]any)["subject_ref"] != "boss/atlas#1" {
		t.Fatalf("%v", items[0])
	}
	id := items[0].(map[string]any)["id"].(string)

	// More activity updates the same row in place (still one row).
	if r := e.do("POST", "/api/v1/repos/boss/atlas/issues/1/comments", map[string]any{"body": "again @mira"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	time.Sleep(300 * time.Millisecond)
	if n := len(list(mira, "state=all")); n != 1 {
		t.Fatalf("one row per subject, got %d", n)
	}

	// Mark read, then a reply from mira notifies the author (boss) but not mira.
	if r := e.do("PATCH", "/api/v1/user/notifications/"+id, map[string]any{"state": "read"}, mira, mcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	waitCount(mira, 0)
	if r := e.do("POST", "/api/v1/repos/boss/atlas/issues/1/comments", map[string]any{"body": "ack"}, mira, mcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	waitCount(boss, 1)
	if got := list(boss, "")[0].(map[string]any)["reason"]; got != "author" {
		t.Fatalf("reason %v", got)
	}
	if count(mira) != 0 {
		t.Fatalf("mira acted herself: %v", list(mira, "state=unread"))
	}

	// Explicit mute wins, even over a mention.
	if r := e.do("DELETE", "/api/v1/repos/boss/atlas/issues/1/subscription", nil, mira, mcsrf); r.Code >= 300 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", "/api/v1/repos/boss/atlas/issues/1/comments", map[string]any{"body": "@mira?"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code)
	}
	time.Sleep(400 * time.Millisecond)
	if count(mira) != 0 {
		t.Fatal("muted thread must not notify")
	}

	// A private Repository's mention never reaches someone without read access.
	if r := e.do("POST", "/api/v1/repos/boss/vault/issues", map[string]any{"title": "Secret", "body": "@mira"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code, r.Body.String())
	}
	time.Sleep(400 * time.Millisecond)
	if count(mira) != 0 {
		t.Fatal("leak: mira cannot read vault")
	}

	// Per-reason preferences: switching mentions off stops them.
	if r := e.do("PUT", "/api/v1/user/notification_settings", map[string]any{"reasons": map[string]bool{"mention": false}}, mira, mcsrf); r.Code != 200 || r.json()["reasons"].(map[string]any)["mention"] != false {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", "/api/v1/repos/boss/atlas/issues", map[string]any{"title": "Two", "body": "@mira"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code)
	}
	time.Sleep(400 * time.Millisecond)
	if count(mira) != 0 {
		t.Fatal("disabled reason must not notify")
	}
	e.do("PUT", "/api/v1/user/notification_settings", map[string]any{"reasons": map[string]bool{"mention": true}}, mira, mcsrf)

	// Watch "all" (existing watches table) delivers subscribed notifications; "ignore" suppresses them.
	if r := e.do("PUT", "/api/v1/repos/boss/atlas/subscription", map[string]any{"mode": "all"}, mira, mcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := e.do("POST", "/api/v1/repos/boss/atlas/issues", map[string]any{"title": "Three", "body": "plain"}, boss, bcsrf); r.Code != 201 {
		t.Fatal(r.Code)
	}
	waitCount(mira, 1)
	if got := list(mira, "")[0].(map[string]any)["reason"]; got != "subscribed" {
		t.Fatalf("reason %v", got)
	}
	e.do("PUT", "/api/v1/repos/boss/atlas/subscription", map[string]any{"mode": "ignore"}, mira, mcsrf)
	e.do("POST", "/api/v1/repos/boss/atlas/issues", map[string]any{"title": "Four", "body": "plain"}, boss, bcsrf)
	time.Sleep(400 * time.Millisecond)
	if count(mira) != 1 {
		t.Fatal("ignore must suppress watch notifications")
	}

	// Mark all read, then done; filters.
	if r := e.do("PUT", "/api/v1/user/notifications", map[string]any{"state": "read"}, mira, mcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	waitCount(mira, 0)
	if r := e.do("PUT", "/api/v1/user/notifications", map[string]any{"state": "done"}, mira, mcsrf); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if n := len(list(mira, "state=all")); n != 0 {
		t.Fatalf("done rows leave All: %d", n)
	}
	if n := len(list(mira, "state=done")); n == 0 {
		t.Fatal("done tab empty")
	}
	// Another user's notification cannot be changed.
	if r := e.do("PATCH", "/api/v1/user/notifications/"+id, map[string]any{"state": "unread"}, boss, bcsrf); r.Code != 404 {
		t.Fatalf("foreign patch: %d", r.Code)
	}
}
