package run

import (
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

func TestStatusFor(t *testing.T) {
	js := func(c ...string) []*store.Job {
		var out []*store.Job
		for _, x := range c {
			j := &store.Job{Status: store.JobCompleted, Conclusion: x}
			if x == "" {
				j.Status = store.JobRunning
			}
			out = append(out, j)
		}
		return out
	}
	cases := []struct {
		name         string
		run          store.Run
		jobs         []*store.Job
		state, descr string
	}{
		{"queued", store.Run{Status: store.RunQueued}, js("", ""), store.StatusPending, "Queued"},
		{"approval", store.Run{Status: store.RunQueued, Approval: store.ApprovalRequired}, js(""), store.StatusPending, "Waiting for approval"},
		{"running", store.Run{Status: store.RunRunning}, js("success", ""), store.StatusPending, "1 of 2 Jobs completed"},
		{"green", store.Run{Status: store.RunCompleted, Conclusion: "success"}, js("success", "success", "skipped", "success"), store.StatusSuccess, "3 of 4 Jobs passed"},
		{"red", store.Run{Status: store.RunCompleted, Conclusion: "failure"}, js("success", "failure"), store.StatusFailure, "1 Job failed"},
		{"timeout is failure", store.Run{Status: store.RunCompleted, Conclusion: "timed_out"}, js("timed_out", "failure"), store.StatusFailure, "2 Jobs failed"},
		{"cancelled", store.Run{Status: store.RunCompleted, Conclusion: "cancelled", Reason: "superseded by #9"}, js("cancelled"), store.StatusError, "Cancelled: superseded by #9"},
		{"skipped only", store.Run{Status: store.RunCompleted, Conclusion: "skipped"}, js("skipped"), store.StatusSuccess, "All Jobs were skipped"},
	}
	for _, c := range cases {
		s, d := StatusFor(&c.run, c.jobs)
		if s != c.state || d != c.descr {
			t.Errorf("%s: %s %q want %s %q", c.name, s, d, c.state, c.descr)
		}
	}
}

func TestStuckReason(t *testing.T) {
	now := time.Now()
	old := now.Add(-time.Minute)
	job := func(spec string, queuedAt *time.Time) *store.Job {
		return &store.Job{Status: store.JobQueued, QueuedAt: queuedAt, Spec: spec}
	}
	online := func(allowShell bool, labels ...string) *store.RunnerRow {
		return &store.RunnerRow{Status: store.RunnerOnline, Labels: labels, AllowShell: allowShell}
	}
	cases := []struct {
		name    string
		j       *store.Job
		runners []*store.RunnerRow
		want    string
	}{
		{"fresh jobs have no hint", job(`{"runner":["gpu"]}`, &now), []*store.RunnerRow{online(false, "linux")}, ""},
		{"no runner online", job(`{}`, &old), []*store.RunnerRow{{Status: store.RunnerUnavailable}}, "No Runner is online to take this Job"},
		{"missing labels", job(`{"runner":["gpu","arm64"]}`, &old), []*store.RunnerRow{online(false, "linux")}, "No Runner with labels [gpu, arm64]"},
		{"shell executor", job(`{"executor":"shell"}`, &old), []*store.RunnerRow{online(false, "linux")}, "No Runner supports executor shell"},
		{"satisfiable", job(`{"runner":["linux"]}`, &old), []*store.RunnerRow{online(false, "linux", "embedded")}, ""},
		{"shell allowed", job(`{"executor":"shell"}`, &old), []*store.RunnerRow{online(true)}, ""},
	}
	for _, c := range cases {
		if got := StuckReason(c.j, c.runners, now); got != c.want {
			t.Errorf("%s: %q want %q", c.name, got, c.want)
		}
	}
	if RunnerNotice([]*store.RunnerRow{{Kind: "embedded", Status: store.RunnerUnavailable, StatusDetail: "No container runtime reachable at x"}}) != "No container runtime reachable at x" {
		t.Fatal("notice")
	}
	if RunnerNotice([]*store.RunnerRow{{Kind: "embedded", Status: store.RunnerOnline}}) != "" {
		t.Fatal("no notice while online")
	}
}

func TestStuckReasonNamesTheMissingScope(t *testing.T) {
	now := time.Now()
	q := now.Add(-time.Minute)
	j := &store.Job{Status: store.JobQueued, QueuedAt: &q, Spec: `{"runner":["linux"]}`}
	mk := func(scope, id string) *store.RunnerRow {
		return &store.RunnerRow{Status: store.RunnerOnline, Kind: "standalone", Labels: []string{"linux"}, Scope: scope, ScopeID: id, LastSeenAt: &now}
	}
	if got := StuckReasonFor(j, []*store.RunnerRow{mk("repo", "other-repo"), mk("owner", "other-owner")}, "r1", "o1", now); !strings.Contains(got, "registered for this Repository, its Owner or the whole site") {
		t.Fatalf("%q", got)
	}
	if got := StuckReasonFor(j, []*store.RunnerRow{mk("owner", "o1")}, "r1", "o1", now); got != "" {
		t.Fatalf("an in-scope Runner can take it: %q", got)
	}
	// an in-scope Runner that lacks the label still gets the label message
	j.Spec = `{"runner":["gpu"]}`
	if got := StuckReasonFor(j, []*store.RunnerRow{mk("site", "")}, "r1", "o1", now); got != "No Runner with labels [gpu]" {
		t.Fatalf("%q", got)
	}
	// a standalone Runner that stopped polling is offline, not usable
	old := now.Add(-5 * time.Minute)
	stale := mk("site", "")
	stale.LastSeenAt = &old
	if got := StuckReasonFor(j, []*store.RunnerRow{stale}, "r1", "o1", now); got != "No Runner is online to take this Job" {
		t.Fatalf("%q", got)
	}
}

func TestStuckReasonBlamesLabelsWhenTheExecutorIsAvailable(t *testing.T) {
	now := time.Now()
	q := now.Add(-time.Minute)
	j := &store.Job{Status: store.JobQueued, QueuedAt: &q, Spec: `{"runner":["mine"],"executor":"shell"}`}
	shellRunner := &store.RunnerRow{Status: store.RunnerOnline, Kind: "embedded", Executor: "shell", AllowShell: true, Labels: []string{"linux"}}
	if got := StuckReasonFor(j, []*store.RunnerRow{shellRunner}, "", "", now); got != "No Runner with labels [mine]" {
		t.Fatalf("%q", got)
	}
	dockerOnly := &store.RunnerRow{Status: store.RunnerOnline, Kind: "embedded", Executor: "docker", Labels: []string{"mine"}}
	if got := StuckReasonFor(j, []*store.RunnerRow{dockerOnly}, "", "", now); got != "No Runner supports executor shell" {
		t.Fatalf("%q", got)
	}
}
