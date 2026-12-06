package trajectory

import (
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

const sample = `{"schema":"clawhammer.trajectory/v1","agent":"scout","client":"claude-code","model":"m","started_at":"2026-11-21T09:12:03Z"}
{"t":0,"kind":"note","title":"Read issue #42"}
{"t":4120,"kind":"tool_call","title":"file_read a.go","data":{"lines":[1,80]}}
{"t":15200,"kind":"command","title":"go test ./...","data":{"exit":1}}
{"t":21400,"kind":"test","title":"3 passed, 1 failed"}
{"t":252000,"kind":"command","title":"go test ./...","data":{"exit":0}}
`

func TestParseAndSummarize(t *testing.T) {
	p, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if p.Header.Agent != "scout" || p.StartedAt == nil || len(p.Steps) != 5 {
		t.Fatalf("parsed: %+v", p)
	}
	s := Summarize(p.Steps)
	if s.Steps != 5 || s.Commands != 2 || s.TestIterations != 1 || s.DurationMS != 252000 {
		t.Fatalf("summary: %+v", s)
	}
	if got := Describe(s); got != "5 steps, 2 commands, 1 test iterations, 4 m 12 s" {
		t.Fatalf("describe: %q", got)
	}
}

func TestParseRejects(t *testing.T) {
	hdr := `{"schema":"clawhammer.trajectory/v1"}` + "\n"
	for name, in := range map[string]string{
		"empty":        "",
		"bad schema":   `{"schema":"x"}`,
		"bad kind":     hdr + `{"t":0,"kind":"magic","title":"x"}`,
		"neg t":        hdr + `{"t":-1,"kind":"note","title":"x"}`,
		"decreasing t": hdr + `{"t":5,"kind":"note","title":"x"}` + "\n" + `{"t":1,"kind":"note","title":"y"}`,
		"no title":     hdr + `{"t":0,"kind":"note"}`,
		"unknown key":  hdr + `{"t":0,"kind":"note","title":"x","zzz":1}`,
		"not json":     hdr + `nope`,
		"bad time":     `{"schema":"clawhammer.trajectory/v1","started_at":"yesterday"}`,
	} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
	if _, err := Parse([]byte(hdr + `{"t":0,"kind":"note","title":"x"` + "\n")); err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("want line number in error, got %v", err)
	}
}

func TestRedaction(t *testing.T) {
	rd := NewRedactor([]string{"hunter2-secret"})
	cases := map[string]string{
		"token ghp_abcdefghijklmnopqrstuvwxyz0123456789 here":                 "token " + Mask + " here",
		"AKIAABCDEFGHIJKLMNOP":                                                Mask,
		"export API_KEY=abcd1234efgh":                                         "export API_KEY=" + Mask,
		"Authorization: Bearer abc.def.ghi-123":                               "Authorization: Bearer " + Mask,
		"password: hunter2-secret":                                            "password: " + Mask,
		"literal hunter2-secret inline":                                       "literal " + Mask + " inline",
		"-----BEGIN RSA PRIVATE KEY-----\nabc\n-----END RSA PRIVATE KEY-----": Mask,
		"eyJhbGciOiJIUzI1.eyJzdWIiOiIxMjM0.SflKxwRJSMeKKF2Q":                  Mask,
		"nothing secret here: go test ./...":                                  "nothing secret here: go test ./...",
	}
	for in, want := range cases {
		if got := rd.String(in); got != want {
			t.Errorf("redact(%q) = %q, want %q", in, got, want)
		}
	}
	steps := []domain.TrajectoryStep{{Kind: "command", Title: "curl -H 'token=zzzz9999'", Data: map[string]any{"env": []any{"password=abcdef"}, "n": 3.0}}}
	rd.Steps(steps)
	if strings.Contains(steps[0].Title, "zzzz9999") || strings.Contains(steps[0].Data["env"].([]any)[0].(string), "abcdef") {
		t.Fatalf("steps not redacted: %+v", steps)
	}
}

func FuzzParseTrajectory(f *testing.F) {
	f.Add([]byte(sample))
	f.Add([]byte(""))
	f.Add([]byte(`{"schema":"clawhammer.trajectory/v1"}` + "\n{"))
	f.Fuzz(func(t *testing.T, b []byte) {
		p, err := Parse(b)
		if err == nil {
			NewRedactor(nil).Steps(p.Steps)
			_ = Describe(Summarize(p.Steps))
		}
	})
}
