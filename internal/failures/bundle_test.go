package failures

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBundleGoldenShape(t *testing.T) {
	ec := 1
	b := JobBundle{
		Run:  RunInfo{ID: "01JD", Number: 318, SHA: "9f3c2e1", Ref: "refs/heads/fix-retry"},
		Job:  JobInfo{Key: "test", Matrix: map[string]string{"go": "1.23"}, Conclusion: "failure", ExitCode: &ec},
		Step: &StepInfo{Index: 0, Name: "unit tests"},
		Failures: []Entry{
			{Tool: "lint", Severity: SevWarning, Kind: KindLint, Path: "b.go", Line: 1, Message: "w", Fingerprint: "lint:w"},
			{Tool: "go-test", Severity: SevError, Kind: KindTest, Test: "TestRetryBackoff/max_attempts", Path: "internal/retry/backoff_test.go", Line: 88,
				Message: "expected 5 attempts, got 4", Fingerprint: "go-test:TestRetryBackoff/max_attempts", FirstSeenRun: 312},
		},
		LogRef: &LogRef{JobID: "01JD", Lines: []int{1204, 1219}},
	}
	out, got, err := BuildJobBundle(b)
	if err != nil {
		t.Fatal(err)
	}
	if got.Failures[0].Severity != SevError || got.Summary.Failed != 1 || got.Summary.Warnings != 1 {
		t.Fatalf("%+v", got)
	}
	s := string(out)
	for _, want := range []string{`"schema": "clawhammer.failures/v1"`, `"exit_code": 1`, `"first_seen_run": 312`, `"lines": [`} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %s in %s", want, s)
		}
	}
	// stable
	out2, _, _ := BuildJobBundle(b)
	if string(out) != string(out2) {
		t.Fatal("not canonical")
	}
	if strings.Index(s, `"schema"`) > strings.Index(s, `"run"`) {
		t.Fatal("struct order")
	}
}

func TestBundleSizeCap(t *testing.T) {
	var es []Entry
	for i := 0; i < 600; i++ {
		es = append(es, Entry{Tool: "x", Severity: SevError, Message: "m", Excerpt: strings.Repeat("e", 4000), Fingerprint: strings.Repeat("f", i%50+1) + string(rune('a'+i%26))})
	}
	out, _, err := BuildJobBundle(JobBundle{Failures: es})
	if err != nil || len(out) > MaxBundle {
		t.Fatal(len(out), err)
	}
}

func TestSARIFRoundTrip(t *testing.T) {
	rb := &RunBundle{Run: RunInfo{Number: 3}, Jobs: []RunJob{{Key: "a", Failures: []Entry{
		{Tool: "eslint", Severity: SevError, Rule: "eqeqeq", Message: "use ===", Path: "a.js", Line: 2, Col: 4, Fingerprint: "eslint:x"},
		{Tool: "junit", Severity: SevError, Test: "T", Message: "boom", Fingerprint: "junit:T"},
	}}}}
	doc := WriteSARIF(rb)
	raw, _ := json.Marshal(doc)
	fs, notice := Parse("sarif", raw)
	if notice != "" || len(fs) != 2 {
		t.Fatalf("%v %+v", notice, fs)
	}
	if fs[0].Tool != "eslint" || fs[0].Path != "a.js" || fs[0].Line != 2 || fs[0].Col != 4 || fs[0].Rule != "eqeqeq" || fs[0].Severity != SevError {
		t.Fatalf("%+v", fs[0])
	}
}
