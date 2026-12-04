package mirror

import (
	"context"
	"strings"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/0funct0ry/clawhammer/internal/domain"
	gclient "github.com/0funct0ry/clawhammer/internal/gitengine/client"
	"github.com/0funct0ry/clawhammer/internal/store"
	"github.com/0funct0ry/clawhammer/internal/testsupport/gitsrv"
)

// pushEnv is an env whose Repository has one commit on main.
func pushEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	if _, err := e.eng.Seed(e.r.OwnerID, e.r.ID, "main", map[string]string{"a.txt": "x"}, "n", "n@x.io", "init", time.Now()); err != nil {
		t.Fatal(err)
	}
	e.r.Owner, e.r.Empty = "owner", false
	return e
}

func remoteRefs(t *testing.T, url string) map[string]string {
	t.Helper()
	m, _, err := gclient.RemoteRefs(context.Background(), url, gclient.Net{})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func rule(err error) string {
	if de, ok := err.(*domain.Error); ok {
		return de.Rule
	}
	return ""
}

func TestPushMirrorSyncPruneAndDebounce(t *testing.T) {
	ctx := context.Background()
	e := pushEnv(t)
	pruned, kept := gitsrv.New(t), gitsrv.New(t)
	yes, no := true, false

	if _, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "push", URL: pruned.URL}); rule(err) != "mirror.confirm_required" {
		t.Fatalf("a push Mirror needs confirmation: %v", err)
	}
	mp, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "push", URL: pruned.URL, Confirm: true, Prune: &yes})
	if err != nil {
		t.Fatal(err)
	}
	mk, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "push", URL: kept.URL, Confirm: true, Prune: &no})
	if err != nil {
		t.Fatal(err)
	}
	if r2, _ := e.st.Q().RepoByID(ctx, e.r.ID); r2.IsMirror {
		t.Fatal("a push Mirror does not make the Repository read-only")
	}
	for _, id := range []string{mp.ID, mk.ID} {
		if err := e.s.SyncOne(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := e.st.Q().MirrorByID(ctx, mp.ID)
	if got.Status != store.MirrorIdle || got.LastSyncAt == nil || got.LastError != "" {
		t.Fatalf("%+v", got)
	}
	local := e.refs(t)
	pr, kr := remoteRefs(t, pruned.URL), remoteRefs(t, kept.URL)
	if pr["refs/heads/main"] != local["refs/heads/main"] || kr["refs/heads/main"] != local["refs/heads/main"] {
		t.Fatalf("main must be pushed: %v %v", pr, kr)
	}
	if pr["refs/heads/trunk"] != "" || pr["refs/tags/v1"] != "" {
		t.Fatalf("prune must delete remote refs the Repository lacks: %v", pr)
	}
	if kr["refs/heads/trunk"] == "" || kr["refs/tags/v1"] == "" {
		t.Fatalf("without prune the remote's extra refs stay: %v", kr)
	}
	// unchanged: a second sync emits no mirror.synced
	before := e.count(t, `SELECT COUNT(*) FROM events WHERE type='mirror.synced' AND repo_id=?`, e.r.ID)
	_ = e.s.SyncOne(ctx, mp.ID)
	if e.count(t, `SELECT COUNT(*) FROM events WHERE type='mirror.synced' AND repo_id=?`, e.r.ID) != before {
		t.Fatal("an unchanged push sync must not emit mirror.synced")
	}

	// a push to the Repository debounces: dirty, due after the debounce, earlier deadline kept
	now := time.Now()
	e.s.Now = func() time.Time { return now }
	e.s.OnEvent(ctx, store.Event{Type: "push", RepoID: e.r.ID})
	got, _ = e.st.Q().MirrorByID(ctx, mp.ID)
	if !got.Dirty || got.NextSyncAt == nil || got.NextSyncAt.Sub(now) < 29*time.Second || got.NextSyncAt.Sub(now) > 31*time.Second {
		t.Fatalf("debounce: %+v", got)
	}
	first := *got.NextSyncAt
	now = now.Add(10 * time.Second)
	e.s.OnEvent(ctx, store.Event{Type: "tag.created", RepoID: e.r.ID})
	got, _ = e.st.Q().MirrorByID(ctx, mp.ID)
	if !got.NextSyncAt.Equal(first) {
		t.Fatalf("a burst must not push the deadline out: %v vs %v", got.NextSyncAt, first)
	}
	e.s.OnEvent(ctx, store.Event{Type: "issue.created", RepoID: e.r.ID}) // ignored
	if n, _ := e.s.Tick(ctx); n != 0 {
		t.Fatalf("nothing is due before the debounce, started %d", n)
	}
	// new commit, then the debounce elapses
	if _, err := e.eng.Seed(e.r.OwnerID, e.r.ID, "feature", map[string]string{"b.txt": "y"}, "n", "n@x.io", "two", time.Now()); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	e.s.Wait()
	n, err := e.s.Tick(ctx)
	if err != nil {
		t.Fatal(err)
	}
	e.s.Wait()
	// both push Mirrors target different hosts? same 127.0.0.1:port differs, so both run
	if n == 0 {
		t.Fatal("the debounced Mirror must be due")
	}
	if remoteRefs(t, pruned.URL)["refs/heads/feature"] == "" {
		t.Fatal("the new branch must reach the push Mirror")
	}
	got, _ = e.st.Q().MirrorByID(ctx, mp.ID)
	if got.Dirty {
		t.Fatal("dirty clears when the sync claims the Mirror")
	}
}

func TestPushMirrorRules(t *testing.T) {
	ctx := context.Background()
	e := pushEnv(t)
	src := gitsrv.New(t)
	yes := true
	// the pull source cannot be a push target
	now := time.Now()
	if err := e.st.Tx(ctx, func(q *store.Q) error {
		return q.InsertMirror(ctx, &store.MirrorRow{ID: domain.NewID(), RepoID: e.r.ID, Direction: store.MirrorPull, Provider: "git", RemoteURL: src.URL, CreatedBy: e.owner.ID, CreatedAt: now, UpdatedAt: now})
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "push", URL: src.URL, Confirm: true}); rule(err) != "mirror.push_to_source" {
		t.Fatalf("%v", err)
	}
	// at most 5 push Mirrors
	var last error
	for i := 0; i < 6; i++ {
		_, last = e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "push", URL: "https://example.com/o/r" + string(rune('a'+i)) + ".git", Confirm: true, Prune: &yes})
	}
	if rule(last) != "mirror.too_many" {
		t.Fatalf("the sixth push Mirror: %v", last)
	}
	// a non-admin may not add Mirrors
	if _, err := e.s.Create(ctx, e.other, e.r, CreateParams{Direction: "push", URL: "https://example.com/x.git", Confirm: true}); rule(err) != "mirror.admin_required" {
		t.Fatalf("%v", err)
	}
}

func TestSSHPushMirrorKeyAndHostPin(t *testing.T) {
	ctx := context.Background()
	e := pushEnv(t)
	m, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "push", URL: "ssh://git@127.0.0.1:2/o/r.git", Confirm: true})
	if err != nil {
		t.Fatal(err)
	}
	if m.RemoteURL != "ssh://127.0.0.1:2/o/r.git" {
		t.Fatalf("%q", m.RemoteURL)
	}
	if !strings.HasPrefix(m.PublicKey, "ssh-ed25519 ") {
		t.Fatalf("public key %q", m.PublicKey)
	}
	if m.Username != "git" {
		t.Fatalf("user %q", m.Username)
	}
	priv, ok := e.s.Secrets.RevealPurpose(ctx, scope(e.r), m.CredentialSecretID, "mirror")
	if !ok {
		t.Fatal("the private key must be stored as a Secret")
	}
	signer, err := gossh.ParsePrivateKey([]byte(priv))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(m.PublicKey)[1]; got != strings.Fields(string(gossh.MarshalAuthorizedKey(signer.PublicKey())))[1] {
		t.Fatal("the public key must match the stored private key")
	}
	// the private key never reaches the row, the error or the result
	_ = e.s.SyncOne(ctx, m.ID)
	got, _ := e.st.Q().MirrorByID(ctx, m.ID)
	if got.Status != store.MirrorFailed || got.LastError == "" || strings.Contains(got.LastError+got.LastResult, "PRIVATE KEY") {
		t.Fatalf("%+v", got)
	}
	// pull Mirrors do not use ssh
	if _, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "pull", URL: "git@127.0.0.1:2/o/r.git"}); rule(err) != "mirror.ssh_unavailable" {
		t.Fatalf("%v", err)
	}
	// host-key pin: first use pins, a different key is refused, Retrust forgets the pin
	if err := e.st.Tx(ctx, func(q *store.Q) error { return q.SetMirrorHostKey(ctx, m.ID, "SHA256:old") }); err != nil {
		t.Fatal(err)
	}
	got, _ = e.st.Q().MirrorByID(ctx, m.ID)
	n := e.s.net(got, priv)
	cfg, err := n.SSH.ClientConfig(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.HostKeyCallback("h", nil, signer.PublicKey()); err == nil || !strings.Contains(err.Error(), "host key changed") {
		t.Fatalf("a changed host key must be refused: %v", err)
	}
	if _, err := e.s.Retrust(ctx, e.owner, e.r, m.ID); err != nil {
		t.Fatal(err)
	}
	got, _ = e.st.Q().MirrorByID(ctx, m.ID)
	if got.SSHHostKey != "" || got.NextSyncAt == nil {
		t.Fatalf("%+v", got)
	}
	cfg, _ = e.s.net(got, priv).SSH.ClientConfig(ctx, nil)
	if err := cfg.HostKeyCallback("h", nil, signer.PublicKey()); err != nil {
		t.Fatalf("after re-trust the first key is pinned: %v", err)
	}
	got, _ = e.st.Q().MirrorByID(ctx, m.ID)
	if got.SSHHostKey != gossh.FingerprintSHA256(signer.PublicKey()) {
		t.Fatalf("the pin must be persisted: %q", got.SSHHostKey)
	}
}

func TestSchedulerLimitsAndBoot(t *testing.T) {
	ctx := context.Background()
	e := pushEnv(t)
	a, b := gitsrv.New(t), gitsrv.New(t)
	zero := 0
	var ids []string
	for _, u := range []string{a.URL, b.URL} {
		m, err := e.s.Create(ctx, e.owner, e.r, CreateParams{Direction: "push", URL: u, Confirm: true, Interval: &zero})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, m.ID)
	}
	e.s.Cfg.MaxConcurrent = 1
	if n, _ := e.s.Tick(ctx); n != 1 {
		t.Fatalf("max_concurrent=1 starts one Mirror, started %d", n)
	}
	e.s.Wait()
	if n, _ := e.s.Tick(ctx); n != 1 {
		t.Fatalf("the second Mirror runs on the next tick, started %d", n)
	}
	e.s.Wait()
	if n, _ := e.s.Tick(ctx); n != 0 {
		t.Fatalf("interval 0 means no further scheduled sync, started %d", n)
	}
	// Sync now bypasses the schedule
	if err := e.s.SyncNow(ctx, e.owner, e.r, ids[0]); err != nil {
		t.Fatal(err)
	}
	if n, _ := e.s.Tick(ctx); n != 1 {
		t.Fatalf("sync now must run at once, started %d", n)
	}
	e.s.Wait()

	// restart: a sync that was running is reset; a dirty Mirror becomes due
	if _, err := e.st.DB.ExecContext(ctx, e.st.Rebind(`UPDATE mirrors SET status='syncing' WHERE id=?`), ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.DB.ExecContext(ctx, e.st.Rebind(`UPDATE mirrors SET dirty=1, next_sync_at=NULL WHERE id=?`), ids[1]); err != nil {
		t.Fatal(err)
	}
	if err := e.s.Boot(ctx); err != nil {
		t.Fatal(err)
	}
	m0, _ := e.st.Q().MirrorByID(ctx, ids[0])
	m1, _ := e.st.Q().MirrorByID(ctx, ids[1])
	if m0.Status != store.MirrorIdle || m1.NextSyncAt == nil || m1.NextSyncAt.After(time.Now().Add(time.Second)) {
		t.Fatalf("%+v %+v", m0, m1)
	}
}
