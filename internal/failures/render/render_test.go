package render

import (
	"bytes"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/failures"
)

func TestTextGolden(t *testing.T) {
	b := &failures.RunBundle{Run: failures.RunInfo{Number: 318}, Jobs: []failures.RunJob{
		{Key: "test", Matrix: map[string]string{"go": "1.23"}, Conclusion: "failure", Failures: []failures.Entry{
			{Severity: "error", Path: "internal/retry/backoff_test.go", Line: 88, Test: "TestRetryBackoff/max_attempts", Message: "expected 5 attempts,\n got 4", FirstSeenRun: 318},
			{Severity: "warning", Path: "a.js", Line: 2, Rule: "eqeqeq", Message: "use ===", FirstSeenRun: 312},
		}},
		{Key: "lint", Conclusion: "success"},
	}, Summary: failures.Summary{Failed: 1, Errors: 1, Warnings: 1}}
	var out bytes.Buffer
	Text(&out, b, false)
	want := "test [go=1.23] (failure)\n" +
		"  error    internal/retry/backoff_test.go:88  TestRetryBackoff/max_attempts  expected 5 attempts, got 4  [new]\n" +
		"  warning  a.js:2  eqeqeq  use ===  [seen before #312]\n" +
		"1 failed, 1 errors, 1 warnings, 0 notes\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	out.Reset()
	Text(&out, b, true)
	if !bytes.Contains(out.Bytes(), []byte("\x1b[31m")) {
		t.Fatal("colour expected")
	}
}
