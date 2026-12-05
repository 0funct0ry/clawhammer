package provider

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClock records sleeps instead of waiting.
type fakeClock struct {
	now    time.Time
	sleeps []time.Duration
}

func (c *fakeClock) Now() time.Time { return c.now }
func (c *fakeClock) Sleep(_ context.Context, d time.Duration) error {
	c.sleeps = append(c.sleeps, d)
	c.now = c.now.Add(d)
	return nil
}

func mk(t *testing.T, kind, web string, h http.Handler, token string) (Provider, *fakeClock, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	clk := &fakeClock{now: time.Unix(1_700_000_000, 0)}
	u := srv.URL + web
	p, err := New(Config{Kind: kind, WebURL: u, Token: token, HTTP: srv.Client(), Clock: clk})
	if err != nil {
		t.Fatal(err)
	}
	return p, clk, srv
}

// ghAPI makes a GitHub provider whose API base is the test server (Enterprise-style /api/v3).
func TestGitHubEnterpriseBaseAndOnlyGET(t *testing.T) {
	var methods []string
	var paths []string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods, paths = append(methods, r.Method), append(paths, r.URL.Path)
		fmt.Fprint(w, `{"name":"b","description":"d","default_branch":"trunk","private":true,"size":12,"clone_url":"https://x/o/b.git","html_url":"https://x/o/b"}`)
	})
	p, _, _ := mk(t, GitHub, "/o/b.git", h, "")
	info, err := p.Info(context.Background())
	if err != nil || info.DefaultBranch != "trunk" || !info.Private {
		t.Fatalf("%+v %v", info, err)
	}
	if paths[0] != "/api/v3/repos/o/b" || methods[0] != "GET" {
		t.Fatalf("%v %v", methods, paths)
	}
}

func TestGitHubIssuesMixedWithPullsAndLinkPagination(t *testing.T) {
	var srvURL string
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v3/repos/o/b/issues" && r.URL.Query().Get("page") == "":
			w.Header().Set("Link", fmt.Sprintf(`<%s/api/v3/repos/o/b/issues?page=2>; rel="next"`, srvURL))
			fmt.Fprint(w, `[{"id":1,"number":1,"title":"bug","state":"closed","state_reason":"not_planned","user":{"login":"octo","id":9,"html_url":"u"},"labels":[{"name":"bug"}],"created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-02T00:00:00Z"},
			{"id":2,"number":2,"title":"pr","state":"open","pull_request":{},"user":{"login":"octo","id":9},"created_at":"2024-01-03T00:00:00Z","updated_at":"2024-01-03T00:00:00Z"}]`)
		case r.URL.Path == "/api/v3/repos/o/b/issues":
			fmt.Fprint(w, `[{"id":3,"number":4,"title":"later","state":"open","created_at":"2024-02-01T00:00:00Z","updated_at":"2024-02-01T00:00:00Z"}]`)
		case r.URL.Path == "/api/v3/repos/o/b/pulls/2":
			fmt.Fprint(w, `{"head":{"ref":"f","sha":"aaa","repo":{"full_name":"fork/b"}},"base":{"ref":"main","sha":"bbb","repo":{"full_name":"o/b"}},"merged":false,"draft":true}`)
		default:
			http.NotFound(w, r)
		}
	})
	p, _, srv := mk(t, GitHub, "/o/b", h, "")
	srvURL = srv.URL
	var got []Issue
	if err := p.Issues(context.Background(), ListOpts{Issues: true, Pull: true}, func(i []Issue) error { got = append(got, i...); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Number != 1 || got[0].StateReason != "not_planned" || got[0].Pull != nil {
		t.Fatalf("%+v", got)
	}
	if got[1].Pull == nil || !got[1].Pull.Fork || !got[1].Pull.Draft || got[1].Pull.HeadSHA != "aaa" || got[2].Number != 4 { // gap: #3 does not exist
		t.Fatalf("%+v", got[1].Pull)
	}
	got = nil
	_ = p.Issues(context.Background(), ListOpts{Pull: true}, func(i []Issue) error { got = append(got, i...); return nil })
	if len(got) != 1 || got[0].Pull == nil {
		t.Fatalf("pull-only %+v", got)
	}
}

func TestGitHubPreviewCountsUseLastLinkNotSearch(t *testing.T) {
	var searched atomic.Bool
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/search/") {
			searched.Store(true)
		}
		w.Header().Set("X-RateLimit-Remaining", "4999")
		last := map[string]string{"/labels": "7", "/milestones": "3", "/releases": "2", "/pulls": "5", "/issues": "12"}
		for suffix, n := range last {
			if strings.HasSuffix(r.URL.Path, suffix) {
				w.Header().Set("Link", fmt.Sprintf(`<http://x/y?page=%s&per_page=1>; rel="last"`, n))
				fmt.Fprint(w, `[{}]`)
				return
			}
		}
		if strings.HasSuffix(r.URL.Path, "/user") {
			fmt.Fprint(w, `{"login":"me","id":1}`)
			return
		}
		fmt.Fprint(w, `{"name":"b","default_branch":"main"}`)
	})
	p, _, _ := mk(t, GitHub, "/o/b", h, "tok")
	pv, err := p.Preview(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	c := pv.Counts
	if c.Labels != 7 || c.Milestones != 3 || c.Releases != 2 || c.PullRequests != 5 || c.Issues != 7 || pv.TokenLogin != "me" || pv.RateRemaining != 4999 || searched.Load() {
		t.Fatalf("%+v %+v", c, pv)
	}
}

func TestUnauthenticatedWarning(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"name":"b"}`) })
	p, _, _ := mk(t, GitHub, "/o/b", h, "")
	pv, _ := p.Preview(context.Background())
	if len(pv.Warnings) == 0 || !strings.Contains(pv.Warnings[0], "60 requests") {
		t.Fatalf("%v", pv.Warnings)
	}
}

func TestRetries5xxThenGivesUp(t *testing.T) {
	var n atomic.Int32
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) < 3 {
			w.WriteHeader(502)
			return
		}
		fmt.Fprint(w, `{"name":"ok"}`)
	})
	p, clk, _ := mk(t, GitHub, "/o/b", h, "")
	if i, err := p.Info(context.Background()); err != nil || i.Name != "ok" || len(clk.sleeps) != 2 {
		t.Fatalf("%v %v %v", i, err, clk.sleeps)
	}
	always := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { n.Add(1); w.WriteHeader(500) })
	n.Store(0)
	p, _, _ = mk(t, GitHub, "/o/b", always, "")
	if _, err := p.Info(context.Background()); err == nil || n.Load() != maxAttempts {
		t.Fatalf("%v attempts=%d", err, n.Load())
	}
}

func TestRateLimitSleepsUntilResetAndSecondaryBackoff(t *testing.T) {
	var step atomic.Int32
	reset := time.Unix(1_700_000_000, 0).Add(90 * time.Second)
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch step.Add(1) {
		case 1: // primary limit nearly exhausted: the NEXT request must wait for the reset
			w.Header().Set("X-RateLimit-Remaining", "2")
			w.Header().Set("X-RateLimit-Reset", fmt.Sprint(reset.Unix()))
			fmt.Fprint(w, `{"name":"a"}`)
		case 2:
			fmt.Fprint(w, `{"name":"b"}`)
		case 3: // secondary limit with Retry-After
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(403)
		default:
			fmt.Fprint(w, `{"name":"c"}`)
		}
	})
	p, clk, _ := mk(t, GitHub, "/o/b", h, "")
	ctx := context.Background()
	_, _ = p.Info(ctx)
	_, _ = p.Info(ctx)
	if len(clk.sleeps) != 1 || clk.sleeps[0] != 90*time.Second {
		t.Fatalf("sleeps %v", clk.sleeps)
	}
	clk.sleeps = nil
	// remaining is still 2 but reset has passed (fake clock advanced), so no pre-sleep; then 403+Retry-After
	if _, err := p.Info(ctx); err != nil || len(clk.sleeps) != 1 || clk.sleeps[0] != 7*time.Second {
		t.Fatalf("%v %v", err, clk.sleeps)
	}
}

func TestAuthNotSentToOtherHostAndTokenScrubbed(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("Authorization leaked to the redirect target")
		}
		_, _ = io.WriteString(w, "bytes")
	}))
	defer other.Close()
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sekrit" {
			t.Errorf("no auth on the first hop: %q", r.Header.Get("Authorization"))
		}
		http.Redirect(w, r, other.URL+"/blob", http.StatusFound)
	}))
	defer src.Close()
	client := src.Client()
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error { // what netguard.Client does
		req.Header.Del("Authorization")
		return nil
	}
	p, err := New(Config{Kind: GitHub, WebURL: src.URL + "/o/b", Token: "sekrit", HTTP: client})
	if err != nil {
		t.Fatal(err)
	}
	rc, err := p.Download(context.Background(), Asset{URL: src.URL + "/a", API: true})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(rc)
	rc.Close()
	if string(b) != "bytes" {
		t.Fatal(string(b))
	}
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	dead.Close()
	p, _ = New(Config{Kind: GitHub, WebURL: dead.URL + "/o/b", Token: "sekrit", HTTP: &http.Client{}, Clock: &fakeClock{}})
	if _, err := p.Info(context.Background()); err == nil || strings.Contains(err.Error(), "sekrit") {
		t.Fatalf("token must be scrubbed: %v", err)
	}
}

func TestGiteaPagingToEmptyPageAndMapping(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/repos/o/b/issues" && r.URL.Query().Get("type") == "issues":
			switch r.URL.Query().Get("page") {
			case "1":
				fmt.Fprint(w, `[{"id":10,"number":3,"title":"i","state":"open","user":{"login":"u","id":2},"is_locked":true,"created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z"}]`)
			case "2":
				fmt.Fprint(w, `[{"id":11,"number":5,"title":"j","state":"closed","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z"}]`)
			default:
				fmt.Fprint(w, `[]`) // short pages must not stop the walk early
			}
		case r.URL.Path == "/api/v1/repos/o/b/issues":
			fmt.Fprint(w, `[]`)
		case r.URL.Path == "/api/v1/repos/o/b/pulls/7/reviews":
			if r.URL.Query().Get("page") != "1" {
				fmt.Fprint(w, `[]`)
				return
			}
			fmt.Fprint(w, `[{"id":1,"state":"APPROVED","user":{"login":"r"},"commit_id":"c1","submitted_at":"2024-01-01T00:00:00Z"},{"id":2,"state":"PENDING"},{"id":3,"state":"REQUEST_CHANGES","dismissed":true}]`)
		case strings.HasSuffix(r.URL.Path, "/reviews/1/comments"):
			if r.URL.Query().Get("page") != "1" {
				fmt.Fprint(w, `[]`)
				return
			}
			fmt.Fprint(w, `[{"id":9,"path":"a.go","position":4,"commit_id":"c1","body":"x","diff_hunk":"@@"}]`)
		case strings.HasSuffix(r.URL.Path, "/comments"):
			fmt.Fprint(w, `[]`)
		default:
			http.NotFound(w, r)
		}
	})
	p, _, _ := mk(t, Forgejo, "/o/b", h, "tok")
	if p.Kind() != Forgejo {
		t.Fatal(p.Kind())
	}
	var got []Issue
	if err := p.Issues(context.Background(), ListOpts{Issues: true, Pull: true}, func(i []Issue) error { got = append(got, i...); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Number != 3 || !got[0].Locked || got[1].Number != 5 {
		t.Fatalf("%+v", got)
	}
	revs, err := p.Reviews(context.Background(), 7)
	if err != nil || len(revs) != 2 || revs[0].State != "approved" || revs[1].State != "dismissed" || len(revs[0].Comments) != 1 || revs[0].Comments[0].Line != 4 || revs[0].Comments[0].Side != "RIGHT" {
		t.Fatalf("%+v %v", revs, err)
	}
	if err := p.ReviewComments(context.Background(), time.Time{}, nil); err != ErrUnsupported {
		t.Fatal(err)
	}
}

func TestGiteaPreviewUsesTotalCountHeader(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/user") {
			fmt.Fprint(w, `{"login":"me"}`)
			return
		}
		if r.URL.Path == "/api/v1/repos/o/b" {
			fmt.Fprint(w, `{"name":"b","default_branch":"main"}`)
			return
		}
		w.Header().Set("X-Total-Count", "42")
		fmt.Fprint(w, `[]`)
	})
	p, _, _ := mk(t, Gitea, "/o/b", h, "t")
	pv, err := p.Preview(context.Background())
	if err != nil || pv.Counts.Issues != 42 || pv.Counts.PullRequests != 42 || pv.TokenLogin != "me" {
		t.Fatalf("%+v %v", pv, err)
	}
}

func TestPlainGitURLs(t *testing.T) {
	ok := map[string][2]string{
		"https://h/o/r.git":   {"https://h/o/r.git", ""},
		"git@h.com:o/r.git":   {"ssh://h.com/o/r.git", "git"},
		"ssh://git@h/o/r.git": {"ssh://h/o/r.git", "git"},
	}
	for in, want := range ok {
		c, u, err := NormalizeGitURL(in)
		if err != nil || c != want[0] || u != want[1] {
			t.Errorf("%s → %q %q %v", in, c, u, err)
		}
	}
	for _, bad := range []string{"https://user:pw@h/o/r", "https://tok@h/o/r", "ssh://git:pw@h/o/r", "file:///etc", "ftp://h/x", "nonsense"} {
		if _, _, err := NormalizeGitURL(bad); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
	p, err := New(Config{Kind: Git, WebURL: "http://h/o/r.git"})
	if err != nil {
		t.Fatal(err)
	}
	pv, _ := p.Preview(context.Background())
	if pv.Info.Name != "r" || len(pv.Warnings) != 2 || pv.Counts.Issues != -1 {
		t.Fatalf("%+v", pv)
	}
	if err := p.Labels(context.Background(), nil); err != ErrUnsupported {
		t.Fatal(err)
	}
	if _, err := New(Config{Kind: GitHub, WebURL: "https://tok@github.com/o/b"}); err == nil || !strings.Contains(err.Error(), "remote.url.userinfo") {
		t.Fatal(err)
	}
}
