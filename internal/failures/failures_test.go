package failures

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormPath(t *testing.T) {
	for in, want := range map[string]string{
		"/workspace/a/b.go": "a/b.go", "file:///workspace/x.go": "x.go", `a\b\c.go`: "a/b/c.go", "./z.go": "z.go",
		"../etc/passwd": "", "/etc/passwd": "", "C:\\x\\y.go": "", "a/../b.go": "", "": "",
	} {
		if got := NormPath(in); got != want {
			t.Errorf("%q: %q want %q", in, got, want)
		}
	}
}

func TestFingerprintStability(t *testing.T) {
	a := Finding{Tool: "eslint", Kind: KindLint, Rule: "no-unused-vars", Path: "a.js", Line: 3, Message: "'foo' is defined but never used at 12:30 id deadbeef01"}
	b := a
	b.Line = 99
	b.Message = "'barbaz' is defined but never used at 55:2 id cafebabe99"
	if Fingerprint(a) != Fingerprint(b) {
		t.Fatalf("%s != %s", Fingerprint(a), Fingerprint(b))
	}
	b.Rule = "other"
	if Fingerprint(a) == Fingerprint(b) {
		t.Fatal("rule must matter")
	}
	tf := Finding{Tool: "go-test", Kind: KindTest, Test: "TestRetryBackoff/max_attempts", Message: "x"}
	if Fingerprint(tf) != "go-test:TestRetryBackoff/max_attempts" {
		t.Fatal(Fingerprint(tf))
	}
	long := Finding{Tool: "t", Kind: KindTest, Test: strings.Repeat("a", 500)}
	if got := Fingerprint(long); len(got) > MaxFPLen {
		t.Fatal(len(got))
	}
	fp1, fp2 := Fingerprint(long), Fingerprint(long)
	if fp1 != fp2 {
		t.Fatal("deterministic")
	}
}

func TestFinalizeCollapseOrderCap(t *testing.T) {
	in := []Finding{
		{Tool: "x", Severity: SevNote, Message: "n"},
		{Tool: "x", Severity: SevError, Message: "e"},
		{Tool: "x", Severity: SevError, Message: "e"},
	}
	out, _ := Finalize(in)
	if len(out) != 2 || out[0].Severity != SevError || out[0].Occurrences != 2 {
		t.Fatalf("%+v", out)
	}
	var many []Finding
	for i := 0; i < MaxPerJob+7; i++ {
		many = append(many, Finding{Tool: "x", Message: strings.Repeat("m", i+1)})
	}
	out, dropped := Finalize(many)
	if len(out) != MaxPerJob || dropped != 7 {
		t.Fatal(len(out), dropped)
	}
}

func parseOne(t *testing.T, format, in string) []Finding {
	t.Helper()
	fs, n := Parse(format, []byte(in))
	if n != "" && len(fs) == 1 && fs[0].Rule == "report.malformed" {
		t.Fatalf("malformed: %s", n)
	}
	return fs
}

func TestJUnit(t *testing.T) {
	fs := parseOne(t, "junit", `<testsuites><testsuite name="s"><testsuite name="n">
<testcase classname="pkg.T" name="a" file="src/a.py" line="7"><failure message="boom">trace</failure><system-out>out</system-out></testcase>
<testcase classname="pkg.T" name="ok"/><testcase classname="pkg.T" name="sk"><skipped/></testcase>
<testcase classname="pkg.T" name="e"><error type="E">at /workspace/x/y.js:12:3 bad</error></testcase></testsuite></testsuite></testsuites>`)
	if len(fs) != 2 || fs[0].Test != "pkg.T.a" || fs[0].Path != "src/a.py" || fs[0].Line != 7 || fs[0].Excerpt != "out" {
		t.Fatalf("%+v", fs)
	}
	if fs[1].Path != "/workspace/x/y.js" || fs[1].Line != 12 || fs[1].Message != "at /workspace/x/y.js:12:3 bad" {
		t.Fatalf("%+v", fs[1])
	}
	one := parseOne(t, "junit", `<testsuite><testcase name="x"><failure/></testcase></testsuite>`)
	if len(one) != 1 || one[0].Message != "test failed" {
		t.Fatalf("%+v", one)
	}
}

func TestXMLHostile(t *testing.T) {
	for _, in := range []string{
		`<?xml version="1.0"?><!DOCTYPE x [<!ENTITY a SYSTEM "file:///etc/passwd">]><testsuite>&a;</testsuite>`,
		`<!DOCTYPE lolz [<!ENTITY lol "lol"><!ENTITY lol2 "&lol;&lol;">]><testsuite>&lol2;</testsuite>`,
	} {
		for _, f := range []string{"junit", "checkstyle"} {
			fs, n := Parse(f, []byte(in))
			if n == "" || len(fs) != 1 || fs[0].Rule != "report.malformed" {
				t.Fatalf("%s accepted hostile xml", f)
			}
		}
	}
}

func TestGoTest(t *testing.T) {
	in := `{"Action":"run","Package":"p","Test":"TestA"}
{"Action":"output","Package":"p","Test":"TestA","Output":"    a_test.go:88: expected 5 attempts, got 4\n"}
{"Action":"output","Package":"p","Test":"TestA/sub","Output":"    a_test.go:90: sub bad\n"}
{"Action":"fail","Package":"p","Test":"TestA/sub"}
{"Action":"fail","Package":"p","Test":"TestA"}
{"Action":"fail","Package":"p"}
{"Action":"output","Package":"q","Output":"q.go:3:1: undefined: x\nFAIL q [build failed]\n"}
{"Action":"fail","Package":"q","FailedBuild":"q"}
{"Action":"pass","Package":"r","Test":"TestOK"}`
	fs := parseOne(t, "go-test-json", in)
	if len(fs) != 2 {
		t.Fatalf("%+v", fs)
	}
	if fs[0].Test != "TestA/sub" || fs[0].Path != "a_test.go" || fs[0].Line != 90 || fs[0].Message != "sub bad" {
		t.Fatalf("%+v", fs[0])
	}
	if fs[1].Kind != KindBuild || fs[1].Path != "q.go" {
		t.Fatalf("%+v", fs[1])
	}
	if fs, _ := Parse("go-test-json", []byte("hello")); len(fs) != 1 || fs[0].Rule != "report.malformed" {
		t.Fatal("non-json must be malformed")
	}
}

func TestSARIF(t *testing.T) {
	fs := parseOne(t, "sarif", `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"gosec"}},"results":[
{"ruleId":"G101","level":"error","message":{"text":"hardcoded"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"file:///workspace/a.go"},"region":{"startLine":4,"startColumn":2,"endLine":5}}}]},
{"ruleId":"X","message":{"text":"no level"}},
{"ruleId":"S","level":"error","message":{"text":"skip"},"suppressions":[{"kind":"inSource"}]}]}]}`)
	if len(fs) != 2 || fs[0].Tool != "gosec" || fs[0].Line != 4 || fs[0].EndLine != 5 || fs[1].Severity != SevWarning {
		t.Fatalf("%+v", fs)
	}
	if _, n := Parse("sarif", []byte(`{"version":"2.0.0","runs":[]}`)); n == "" {
		t.Fatal("version notice expected")
	}
}

func TestTAP(t *testing.T) {
	fs := parseOne(t, "tap", "TAP version 13\n1..4\nok 1 - fine\nnot ok 2 - broken\n  ---\n  message: 'nope'\n  file: lib/a.js\n  line: 9\n  ...\nnot ok 3 - later # TODO x\nnot ok 4 - skipped # SKIP y\nBail out! db down\n")
	if len(fs) != 2 || fs[0].Test != "broken" || fs[0].Path != "lib/a.js" || fs[0].Line != 9 || fs[0].Message != "nope" || fs[1].Test != "bail-out" {
		t.Fatalf("%+v", fs)
	}
}

func TestCheckstyleESLint(t *testing.T) {
	fs := parseOne(t, "checkstyle", `<checkstyle><file name="A.java"><error line="3" column="4" severity="warning" message="m" source="r.X"/><error line="1" severity="info" message="i" source="r.Y"/></file></checkstyle>`)
	if len(fs) != 2 || fs[0].Severity != SevWarning || fs[0].Rule != "r.X" || fs[1].Severity != SevNote {
		t.Fatalf("%+v", fs)
	}
	fs = parseOne(t, "eslint-json", `[{"filePath":"/workspace/a.js","messages":[{"ruleId":"eqeqeq","severity":2,"message":"m","line":2,"column":3},{"ruleId":null,"severity":1,"message":"parse","fatal":true,"line":1}]}]`)
	if len(fs) != 2 || fs[0].Severity != SevError || fs[1].Severity != SevError || fs[0].Path != "/workspace/a.js" {
		t.Fatalf("%+v", fs)
	}
	if out, _ := Finalize(fs); out[0].Path != "a.js" {
		t.Fatalf("%+v", out[0])
	}
}

func TestCargo(t *testing.T) {
	fs := parseOne(t, "cargo-test-json", `{"type":"test","event":"failed","name":"tests::x","stdout":"thread 'x' panicked at src/lib.rs:10:5:\nassertion failed\n"}
{"reason":"compiler-message","message":{"level":"error","message":"mismatched types","code":{"code":"E0308"},"spans":[{"file_name":"src/m.rs","line_start":3,"column_start":1,"line_end":3,"is_primary":true}]}}
{"type":"test","event":"ok","name":"tests::y"}`)
	if len(fs) != 2 || fs[0].Path != "src/lib.rs" || fs[0].Line != 10 || fs[0].Message != "assertion failed" || fs[1].Rule != "E0308" {
		t.Fatalf("%+v", fs)
	}
}

func TestEmptyUnknownOversize(t *testing.T) {
	if fs, n := Parse("junit", nil); fs != nil || n != "" {
		t.Fatal("empty is not an error")
	}
	if fs, _ := Parse("nope", []byte("x")); len(fs) != 1 {
		t.Fatal("unknown format")
	}
	if fs, _ := Parse("tap", make([]byte, MaxInput+1)); len(fs) != 1 || fs[0].Rule != "report.malformed" {
		t.Fatal("oversize")
	}
	if fs, _ := Parse("tap", []byte("not ok 1 - "+strings.Repeat("x", 2<<20))); len(fs) != 1 || fs[0].Rule != "report.malformed" {
		t.Fatal("line limit")
	}
	fs, _ := Parse("junit", []byte("<testsuite><testcase name=\"a\xffb\"><failure/></testcase></testsuite>"))
	if out, _ := Finalize(fs); len(out) != 1 || !utf8.ValidString(out[0].Test) {
		t.Fatal("invalid utf-8 must be replaced")
	}
}

func TestHeuristic(t *testing.T) {
	log := []string{
		"\x1b[31m./cmd/main.go:12:5: undefined: foo\x1b[0m",
		"see https://example.com:8080/x.html: nope",
		`C:\src\a.go:3: bad`,
		"internal/x.ts:4:1: warning: unused",
		"internal/x.ts:4:1: warning: unused",
		`  File "app/m.py", line 9, in run`,
		"    x()",
		"ValueError: bad",
		"panic: boom",
		"\t/workspace/svc/h.go:77 +0x1d",
	}
	fs := Heuristic(log, nil, StepFailure{JobKey: "test", Name: "go test", Index: 2, ExitCode: 1})
	if len(fs) != 5 {
		t.Fatalf("%d %+v", len(fs), fs)
	}
	if fs[0].Path != "cmd/main.go" && fs[0].Path != "./cmd/main.go" || fs[0].Line != 12 || fs[0].Message != "undefined: foo" {
		t.Fatalf("%+v", fs[0])
	}
	if fs[2].Message != "ValueError: bad" || fs[3].Path != "/workspace/svc/h.go" {
		t.Fatalf("%+v %+v", fs[2], fs[3])
	}
	last := fs[len(fs)-1]
	if last.Tool != "step" || last.Message != `step "go test" exited with code 1` || last.Fingerprint != "step:test:go test" {
		t.Fatalf("%+v", last)
	}
	if got := Heuristic(nil, nil, StepFailure{Cancelled: true}); got != nil {
		t.Fatal("cancelled yields none")
	}
	if to := Heuristic(nil, nil, StepFailure{Name: "b", TimedOut: true, Timeout: "5m"}); to[0].Message != `step "b" timed out after 5m` {
		t.Fatal(to[0].Message)
	}
	big := make([]string, 1000)
	for i := range big {
		big[i] = "a.go:" + strings.Repeat("1", 1) + ": e" + strings.Repeat("x", i%3)
	}
	for i := 0; i < 700; i++ {
		big[i] = "old/f.go:1: old"
	}
	if got := Heuristic(big, nil, StepFailure{}); len(got) > MaxHeuristic+1 {
		t.Fatal(len(got))
	}
}

func FuzzParse(f *testing.F) {
	seeds := map[string]string{
		"junit": `<testsuite><testcase name="a"><failure message="m"/></testcase></testsuite>`, "go-test-json": `{"Action":"fail","Package":"p","Test":"T"}`,
		"sarif": `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"x"}},"results":[{"message":{"text":"m"}}]}]}`,
		"tap":   "not ok 1 - a\n", "checkstyle": `<checkstyle><file name="a"><error line="1" severity="error" message="m"/></file></checkstyle>`,
		"eslint-json": `[{"filePath":"a","messages":[{"severity":2,"message":"m"}]}]`, "cargo-test-json": `{"type":"test","event":"failed","name":"x"}`,
	}
	for i, fm := range Formats {
		f.Add(uint8(i), []byte(seeds[fm]))
	}
	f.Fuzz(func(t *testing.T, i uint8, data []byte) {
		fs, _ := Parse(Formats[int(i)%len(Formats)], data)
		Finalize(fs)
	})
}
