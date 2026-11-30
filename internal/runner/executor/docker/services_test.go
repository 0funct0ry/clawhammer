package docker

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

func svcExec(t *testing.T) (*fakeDaemon, *Executor) {
	f, e := newExec(t)
	e.Cfg.ServicePoll = time.Millisecond
	e.Cfg.ServiceSettle = 5 * time.Millisecond
	e.Cfg.ServiceWait = 300 * time.Millisecond
	return f, e
}

func withServices(svcs ...proto.ServiceSpec) *proto.JobPayload {
	p := payload(proto.StepSpec{Name: "s", Run: "x"})
	p.Services = svcs
	return p
}

func createFor(f *fakeDaemon, name string) map[string]any {
	for _, c := range f.creates {
		if c["name"] == "cwh-svc-J1-"+name {
			return c
		}
	}
	return nil
}

func TestServicesStartHardenedWithAliasHealthcheckAndAreRemoved(t *testing.T) {
	f, e := svcExec(t)
	f.svcState = map[string][]map[string]any{
		"db":    {{"Running": true, "Status": "running", "Health": map[string]any{"Status": "starting"}}, {"Running": true, "Status": "running", "Health": map[string]any{"Status": "healthy"}}},
		"cache": {{"Running": true, "Status": "running"}},
	}
	p := withServices(
		proto.ServiceSpec{Name: "db", Image: "present:pg", Env: map[string]string{"POSTGRES_PASSWORD": "pw"}, Ports: []int{5432}, Healthcheck: &proto.HealthSpec{Command: []string{"pg_isready", "-U", "postgres"}, Interval: "2s", Retries: 7}},
		proto.ServiceSpec{Name: "cache", Image: "present:redis", Command: []string{"redis-server", "--save", ""}},
	)
	sk := &sink{}
	res := e.Run(context.Background(), p, sk)
	if res.Conclusion != "success" {
		t.Fatalf("%+v %v", res, sk.lines)
	}
	db, cache := createFor(f, "db"), createFor(f, "cache")
	if db == nil || cache == nil {
		t.Fatalf("both services must be created: %v", f.creates)
	}
	h := db["HostConfig"].(map[string]any)
	if h["Init"] != true || h["Privileged"] != false || h["PublishAllPorts"] != false || h["Memory"].(float64) != 512<<20 || h["Binds"] != nil {
		t.Fatalf("hardening / no published ports / no workspace volume: %v", h)
	}
	if h["SecurityOpt"].([]any)[0] != "no-new-privileges" {
		t.Fatal("no-new-privileges")
	}
	ep := db["NetworkingConfig"].(map[string]any)["EndpointsConfig"].(map[string]any)["cwh-job-J1"].(map[string]any)
	if ep["Aliases"].([]any)[0] != "db" {
		t.Fatalf("alias: %v", ep)
	}
	hc := db["Healthcheck"].(map[string]any)
	if hc["Test"].([]any)[0] != "CMD" || hc["Test"].([]any)[1] != "pg_isready" || hc["Retries"].(float64) != 7 || hc["Interval"].(float64) != float64(2*time.Second) {
		t.Fatalf("healthcheck: %v", hc)
	}
	if env := db["Env"].([]any); len(env) != 1 || env[0] != "POSTGRES_PASSWORD=pw" {
		t.Fatalf("env: %v", env)
	}
	if cache["Healthcheck"] != nil || cache["Cmd"].([]any)[0] != "redis-server" {
		t.Fatalf("command override only when given; no healthcheck when not declared: %v", cache)
	}
	for _, n := range []string{"svc:db", "svc:cache"} {
		gone := false
		for _, r := range f.removed {
			gone = gone || strings.Contains(r, n)
		}
		if !gone {
			t.Errorf("service %s must be removed at the end", n)
		}
	}
	if !sk.has("service db is healthy") || !sk.has("service cache is running") {
		t.Fatalf("%v", sk.lines)
	}
}

type lineSink struct {
	sink
	svc []string
}

func (s *lineSink) Line(step int, stream, text string) {
	if step == ServiceLogStep {
		s.mu.Lock()
		s.svc = append(s.svc, text)
		s.mu.Unlock()
		return
	}
	s.sink.Line(step, stream, text)
}

func TestServiceUnhealthyFailsJobAndDumpsLogs(t *testing.T) {
	f, e := svcExec(t)
	f.svcState = map[string][]map[string]any{"db": {{"Running": true, "Status": "running", "Health": map[string]any{"Status": "unhealthy"}}}}
	f.svcLogs = map[string]string{"db": "starting\nFATAL: password authentication failed\n"}
	sk := &lineSink{}
	res := e.Run(context.Background(), withServices(proto.ServiceSpec{Name: "db", Image: "present:pg", Healthcheck: &proto.HealthSpec{Command: []string{"x"}}}), sk)
	if res.Conclusion != "failure" || res.Infrastructure || !strings.Contains(res.Reason, `service "db" is unhealthy`) {
		t.Fatalf("%+v", res)
	}
	if len(sk.svc) != 2 || sk.svc[1] != "[db] FATAL: password authentication failed" {
		t.Fatalf("service logs: %v", sk.svc)
	}
	if len(f.puts) != 0 {
		t.Fatal("nothing is checked out when services fail")
	}
}

func TestServiceEarlyExitAndTimeout(t *testing.T) {
	f, e := svcExec(t)
	f.svcState = map[string][]map[string]any{"a": {{"Running": false, "Status": "exited", "ExitCode": 3}}}
	res := e.Run(context.Background(), withServices(proto.ServiceSpec{Name: "a", Image: "present:x"}), &sink{})
	if res.Conclusion != "failure" || !strings.Contains(res.Reason, "exited with code 3") {
		t.Fatalf("%+v", res)
	}
	f2, e2 := svcExec(t)
	f2.svcState = map[string][]map[string]any{"slow": {{"Running": true, "Status": "running", "Health": map[string]any{"Status": "starting"}}}}
	res = e2.Run(context.Background(), withServices(proto.ServiceSpec{Name: "slow", Image: "present:x", Healthcheck: &proto.HealthSpec{Command: []string{"x"}}}), &sink{})
	if res.Conclusion != "failure" || !strings.Contains(res.Reason, "was not ready") {
		t.Fatalf("%+v", res)
	}
}

func TestServicePullFailureFailsTheJob(t *testing.T) {
	f, e := svcExec(t)
	f.pullErr = "pull access denied"
	p := withServices(proto.ServiceSpec{Name: "db", Image: "private/x:1"})
	p.Image = "present:1"
	res := e.Run(context.Background(), p, &sink{})
	if res.Conclusion != "failure" || res.Infrastructure {
		t.Fatalf("%+v", res)
	}
}

func TestServiceLogsAlsoDumpedWhenAStepFails(t *testing.T) {
	f, e := svcExec(t)
	f.svcLogs = map[string]string{"db": "slow query\n"}
	f.execPlan = map[int]execBehaviour{1: {exit: 1}}
	sk := &lineSink{}
	res := e.Run(context.Background(), withServices(proto.ServiceSpec{Name: "db", Image: "present:x"}), sk)
	if res.Conclusion != "failure" || len(sk.svc) != 1 || sk.svc[0] != "[db] slow query" {
		t.Fatalf("%+v %v", res, sk.svc)
	}
	// a green Job does not dump
	f2, e2 := svcExec(t)
	f2.svcLogs = map[string]string{"db": "noise\n"}
	sk2 := &lineSink{}
	if r := e2.Run(context.Background(), withServices(proto.ServiceSpec{Name: "db", Image: "present:x"}), sk2); r.Conclusion != "success" || len(sk2.svc) != 0 {
		t.Fatalf("%+v %v", r, sk2.svc)
	}
}
