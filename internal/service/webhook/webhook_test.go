package webhook

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/event"
	"github.com/0funct0ry/clawhammer/internal/netguard"
	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/store"
)

type fixture struct {
	s   *Service
	h   *store.Webhook
	now time.Time
}

func newFixture(t *testing.T, url, sec string) *fixture {
	t.Helper()
	st, err := store.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "t.db"), 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if _, err := st.Up(context.Background()); err != nil {
		t.Fatal(err)
	}
	box, _ := secret.NewBox(make([]byte, 32))
	f := &fixture{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	f.s = &Service{Store: st, Box: box, Guard: &netguard.Guard{AllowPrivate: true}, Version: "t", Now: func() time.Time { return f.now }}
	h := &store.Webhook{ID: domain.NewID(), ScopeKind: "repo", ScopeID: "r1", URL: url, Format: "json", ContentType: "json", Events: []string{"*"}, Active: true, CreatedAt: f.now, UpdatedAt: f.now}
	h.SecretEnc, _ = f.s.seal(h.ID, sec)
	h.SecretSet = sec != ""
	if err := st.Q().InsertWebhook(context.Background(), h); err != nil {
		t.Fatal(err)
	}
	f.h = h
	return f
}

func (f *fixture) delivery(t *testing.T, eventID, redeliveryOf string) *store.Delivery {
	t.Helper()
	d := &store.Delivery{ID: domain.NewID(), WebhookID: f.h.ID, EventID: eventID, EventType: "push", Status: "pending", RequestBody: `{"a":1}`, RedeliveryOf: redeliveryOf, CreatedAt: f.now}
	if _, err := f.s.Store.Q().InsertDelivery(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	return d
}

func (f *fixture) hook(t *testing.T) *store.Webhook {
	h, err := f.s.Store.Q().WebhookByID(context.Background(), f.h.ID)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestSignatureVector(t *testing.T) { // GitHub's documented example
	if got := Sign("It's a Secret to Everybody", []byte("Hello, World!")); got != "757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17" {
		t.Fatal(got)
	}
}

func TestSuccessHeadersAndSecretNeverStored(t *testing.T) {
	var gotSig, gotAlias, gotEvent, gotDelivery, gotUA string
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSig, gotAlias, gotEvent, gotDelivery, gotUA = r.Header.Get("X-Clawhammer-Signature"), r.Header.Get("X-Hub-Signature-256"), r.Header.Get("X-Clawhammer-Event"), r.Header.Get("X-Clawhammer-Delivery"), r.UserAgent()
		body = make([]byte, 100)
		n, _ := r.Body.Read(body)
		body = body[:n]
		w.Header().Set("Set-Cookie", "s=1")
		w.WriteHeader(204)
	}))
	defer srv.Close()
	f := newFixture(t, srv.URL, "topsecret")
	f.h.ConsecutiveFailures = 3
	_ = f.s.Store.Q().UpdateWebhook(context.Background(), f.h, f.now)
	d := f.delivery(t, "e1", "")
	if err := f.s.Process(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	got, _ := f.s.Store.Q().DeliveryByID(context.Background(), d.ID)
	want := "sha256=" + Sign("topsecret", body)
	if got.Status != "success" || gotSig != want || gotAlias != want || gotEvent != "push" || gotDelivery != d.ID || gotUA != "Clawhammer/t" {
		t.Fatalf("%+v sig=%q", got, gotSig)
	}
	if strings.Contains(got.RequestHeaders, "topsecret") || !strings.Contains(got.RequestHeaders, want) {
		t.Fatalf("headers must carry the signature, never the secret: %s", got.RequestHeaders)
	}
	if strings.Contains(got.ResponseHeaders, "s=1") {
		t.Fatalf("Set-Cookie must be redacted: %s", got.ResponseHeaders)
	}
	if f.hook(t).ConsecutiveFailures != 0 {
		t.Fatal("success must reset the counter")
	}
}

func TestNoSecretNoSignature(t *testing.T) {
	var sig string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { sig = r.Header.Get("X-Clawhammer-Signature") }))
	defer srv.Close()
	f := newFixture(t, srv.URL, "")
	if err := f.s.Process(context.Background(), f.delivery(t, "e1", "")); err != nil || sig != "" {
		t.Fatal(err, sig)
	}
}

func TestRetryScheduleThenFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer srv.Close()
	f := newFixture(t, srv.URL, "s")
	d := f.delivery(t, "e1", "")
	for i, wait := range RetrySchedule {
		if err := f.s.Process(context.Background(), d); err != nil {
			t.Fatal(err)
		}
		if d.Status != "retrying" || d.Attempt != i+1 || !d.NextAttemptAt.Equal(f.now.Add(wait)) {
			t.Fatalf("attempt %d: %s next=%v", i+1, d.Status, d.NextAttemptAt)
		}
		if due, _ := f.s.Store.Q().DueDeliveries(context.Background(), f.now, 10); len(due) != 0 {
			t.Fatal("must not be due before its time")
		}
		f.now = f.now.Add(wait)
		if due, _ := f.s.Store.Q().DueDeliveries(context.Background(), f.now, 10); len(due) != 1 {
			t.Fatal("must be due after its time")
		}
	}
	if err := f.s.Process(context.Background(), d); err != nil {
		t.Fatal(err)
	}
	if d.Status != "failed" || d.Attempt != 6 || f.hook(t).ConsecutiveFailures != 1 {
		t.Fatalf("%s attempt %d failures %d", d.Status, d.Attempt, f.hook(t).ConsecutiveFailures)
	}
}

func TestPermanent4xxAndRetryAfter(t *testing.T) {
	code, ra := 400, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ra != "" {
			w.Header().Set("Retry-After", ra)
		}
		w.WriteHeader(code)
	}))
	defer srv.Close()
	f := newFixture(t, srv.URL, "s")
	d := f.delivery(t, "e1", "")
	_ = f.s.Process(context.Background(), d)
	if d.Status != "failed" || d.Attempt != 1 {
		t.Fatalf("4xx must fail permanently: %s", d.Status)
	}
	code, ra = 429, "120"
	d2 := f.delivery(t, "e2", "")
	_ = f.s.Process(context.Background(), d2)
	if d2.Status != "retrying" || !d2.NextAttemptAt.Equal(f.now.Add(2*time.Minute)) {
		t.Fatalf("Retry-After: %s %v", d2.Status, d2.NextAttemptAt)
	}
	ra = "999999"
	d3 := f.delivery(t, "e3", "")
	_ = f.s.Process(context.Background(), d3)
	if !d3.NextAttemptAt.Equal(f.now.Add(MaxRetryAfter)) {
		t.Fatalf("Retry-After is capped at 6h: %v", d3.NextAttemptAt)
	}
}

func TestTimeoutIsRetryable(t *testing.T) {
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-block }))
	defer srv.Close()
	defer close(block)
	f := newFixture(t, srv.URL, "s")
	f.s.Guard = &netguard.Guard{AllowPrivate: true}
	d := f.delivery(t, "e1", "")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_ = f.s.Process(ctx, d)
	if d.Status != "retrying" || d.Error == "" {
		t.Fatalf("%s %q", d.Status, d.Error)
	}
}

func TestAutoDisableAtFiftyConsecutive(t *testing.T) {
	code := 400
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
	defer srv.Close()
	f := newFixture(t, srv.URL, "s")
	disabled := 0
	f.s.OnDisabled = func(context.Context, *store.Webhook) { disabled++ }
	for i := 0; i < 49; i++ {
		_ = f.s.Process(context.Background(), f.delivery(t, "e"+string(rune('A'+i%26))+strings.Repeat("x", i), ""))
	}
	if h := f.hook(t); !h.Active || h.ConsecutiveFailures != 49 {
		t.Fatalf("active=%v failures=%d", h.Active, h.ConsecutiveFailures)
	}
	code = 200 // a success resets the counter
	_ = f.s.Process(context.Background(), f.delivery(t, "ok", ""))
	if f.hook(t).ConsecutiveFailures != 0 {
		t.Fatal("success must reset")
	}
	code = 400
	for i := 0; i < 50; i++ {
		_ = f.s.Process(context.Background(), f.delivery(t, "n"+strings.Repeat("y", i+1), ""))
	}
	h := f.hook(t)
	if h.Active || h.DisabledReason == "" || disabled != 1 {
		t.Fatalf("active=%v reason=%q disabled=%d", h.Active, h.DisabledReason, disabled)
	}
}

func TestRedeliveryIsOneShotAndNotCounted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer srv.Close()
	f := newFixture(t, srv.URL, "s")
	orig := f.delivery(t, "e1", "")
	d := f.delivery(t, "e1", orig.ID)
	_ = f.s.Process(context.Background(), d)
	if d.Status != "failed" || d.Attempt != 1 || f.hook(t).ConsecutiveFailures != 0 {
		t.Fatalf("%s attempt %d failures %d", d.Status, d.Attempt, f.hook(t).ConsecutiveFailures)
	}
}

func TestRedirectToPrivateRefused(t *testing.T) {
	priv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer priv.Close()
	pub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, priv.URL, http.StatusFound) }))
	defer pub.Close()
	f := newFixture(t, "http://public.test/hook", "s")
	f.s.Guard = &netguard.Guard{
		Resolver: hostMap{"public.test": netip.MustParseAddr("8.8.8.8")},
		Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, strings.TrimPrefix(pub.URL, "http://"))
		},
	}
	d := f.delivery(t, "e1", "")
	_ = f.s.Process(context.Background(), d)
	if d.Status != "failed" || !strings.Contains(d.Error, "private") {
		t.Fatalf("%s %q", d.Status, d.Error)
	}
}

type hostMap map[string]netip.Addr

func (h hostMap) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	return []netip.Addr{h[host]}, nil
}

func TestMatchingAndFormats(t *testing.T) {
	if !matchEvent([]string{"run.*"}, "run.completed") || matchEvent([]string{"run.*"}, "push") || !matchEvent([]string{"*"}, "x") {
		t.Fatal("event match")
	}
	data := json.RawMessage(`{"ref":"refs/heads/release-1"}`)
	if !matchBranch([]string{"release-*"}, "push", data) || matchBranch([]string{"main"}, "push", data) || !matchBranch([]string{"main"}, "issue.opened", data) {
		t.Fatal("branch filter")
	}
	env := event.Envelope{Type: "issue.opened", Repo: "acme/api", Actor: event.Actor{Slug: "daniel"}, URL: "https://x/acme/api/issues/7", Data: json.RawMessage(`{"number":7,"title":"Bug"}`)}
	for format, wantKey := range map[string]string{"json": `"type":"issue.opened"`, "slack": `"blocks"`, "discord": `"embeds"`, "mattermost": `{"text":"daniel opened issue #7 Bug in acme/api`} {
		b, ct, err := Render(format, "json", env)
		if err != nil || ct != "application/json" || !strings.Contains(string(b), wantKey) {
			t.Errorf("%s: %s %v", format, b, err)
		}
	}
	b, ct, _ := Render("json", "form", env)
	if ct != "application/x-www-form-urlencoded" || !strings.HasPrefix(string(b), "payload=") {
		t.Fatal(string(b))
	}
	long := event.Envelope{Type: "push", Repo: strings.Repeat("r", 5000), Data: json.RawMessage(`{}`)}
	sb, _, _ := Render("slack", "json", long)
	var m struct{ Text string }
	_ = json.Unmarshal(sb, &m)
	if len([]rune(m.Text)) > 3000 {
		t.Fatal("slack text must be capped at 3000")
	}
	if !strings.Contains(Summary(event.Envelope{Type: "tag.created", Repo: "a/b", Actor: event.Actor{Slug: "x"}, URL: "u"}), "tag.created in a/b by x — u") {
		t.Fatal("generic fallback")
	}
}
