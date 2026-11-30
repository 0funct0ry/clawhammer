package app

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// readFrames opens the stream and collects (event, repo) pairs until the stream is quiet.
func readFrames(t *testing.T, url, token, lastID string) (status int, got []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if lastID != "" {
		req.Header.Set("Last-Event-ID", lastID)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return res.StatusCode, nil
	}
	sc := bufio.NewScanner(res.Body)
	var ev string
	for sc.Scan() {
		ln := sc.Text()
		switch {
		case strings.HasPrefix(ln, "event: "):
			ev = strings.TrimPrefix(ln, "event: ")
		case strings.HasPrefix(ln, "data: ") && ev != "":
			var env struct{ Repo string }
			_ = json.Unmarshal([]byte(strings.TrimPrefix(ln, "data: ")), &env)
			got = append(got, ev+" "+env.Repo)
			ev = ""
		}
	}
	return 200, got
}

func TestEventStreamPermissionsAndReplay(t *testing.T) {
	e := newEnv(t, "invite")
	boss, bcsrf := e.setup()
	mira, mcsrf := e.signInAs(boss, bcsrf, "mira")
	for name, vis := range map[string]string{"pub": "public", "priv": "private"} {
		if r := e.do("POST", "/api/v1/repos", map[string]any{"name": name, "visibility": vis}, boss, bcsrf); r.Code != 201 {
			t.Fatal(r.Code, r.Body.String())
		}
	}
	srv := httptest.NewServer(e.h)
	defer srv.Close()
	u := srv.URL + "/api/v1/events?since=2000-01-01T00:00:00Z"

	if code, _ := readFrames(t, srv.URL+"/api/v1/events", "", ""); code != 401 {
		t.Fatalf("anonymous: %d", code)
	}
	noScope := e.newPAT(mira, mcsrf, "plain", "repo:read")
	if code, _ := readFrames(t, u, noScope, ""); code != 403 {
		t.Fatalf("missing events:read: %d", code)
	}
	if code, _ := readFrames(t, u, "", "nope"); code != 401 {
		t.Fatalf("anonymous with id: %d", code)
	}

	miraTok := e.newPAT(mira, mcsrf, "ev", "events:read")
	code, got := readFrames(t, u, miraTok, "")
	if code != 200 || len(got) != 1 || got[0] != "repo.created boss/pub" {
		t.Fatalf("mira must only see the public repo: %d %v", code, got)
	}
	bossTok := e.newPAT(boss, bcsrf, "ev", "events:read")
	_, got = readFrames(t, u, bossTok, "")
	if len(got) != 2 {
		t.Fatalf("owner sees both: %v", got)
	}
	// repeatable repo filter and type filter
	_, got = readFrames(t, u+"&repo=boss/priv", bossTok, "")
	if len(got) != 1 || !strings.HasSuffix(got[0], "boss/priv") {
		t.Fatalf("repo filter: %v", got)
	}
	_, got = readFrames(t, u+"&types=run.*", bossTok, "")
	if len(got) != 0 {
		t.Fatalf("type filter: %v", got)
	}
	// unknown Last-Event-ID => 410 replay_expired
	if code, _ := readFrames(t, srv.URL+"/api/v1/events", bossTok, "01NOSUCHEVENT"); code != 410 {
		t.Fatalf("expired replay: %d", code)
	}
	// resume after the first event yields only the second
	evs, _ := e.mustStore().Q().EventsSinceSeq(context.Background(), 0, 10)
	_, got = readFrames(t, srv.URL+"/api/v1/events", bossTok, evs[0].ID)
	if len(got) != 1 {
		t.Fatalf("resume: %v", got)
	}
}
