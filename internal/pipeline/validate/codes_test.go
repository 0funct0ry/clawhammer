package validate

import (
	"flag"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
	"os"
	"sort"
	"strings"
	"testing"
)

const jobY = "jobs:\n  a:\n    steps:\n      - run: x\n"
const jobT = "[[jobs.a.steps]]\nrun = \"x\"\n"

func vy(body string) string { return "version: 1\n" + body }
func vt(body string) string { return "version = 1\n" + body }

// fixture is one failing input; ptr and line:col are the golden position.
type fixture struct {
	code, yaml, toml, ptr string
	line, col             int // for the YAML fixture; 0 = not asserted
}

// manySchedules builds a Pipeline with 51 schedule entries (the 51st exceeds the registration limit).
func manySchedules(toml bool) string {
	var b strings.Builder
	if toml {
		b.WriteString("version = 1\n")
		for i := 0; i < 51; i++ {
			b.WriteString("[[on.schedule]]\ncron = '0 3 * * *'\n")
		}
		b.WriteString("[[jobs.a.steps]]\nrun = 'x'\n")
		return b.String()
	}
	b.WriteString("version: 1\non:\n  schedule:\n")
	for i := 0; i < 51; i++ {
		b.WriteString("    - cron: '0 3 * * *'\n")
	}
	b.WriteString("jobs:\n  a:\n    steps:\n      - run: x\n")
	return b.String()
}

var fixtures = []fixture{
	{"parse.syntax", "version: 1\n\tbad: [\n", "version = [\n", "", 0, 0},
	{"parse.encoding", "version: 1\x00\n", "version = 1\x00\n", "", 1, 1},
	{"parse.too_large", "#" + strings.Repeat("a", 300<<10), "#" + strings.Repeat("a", 300<<10), "", 1, 1},
	{"parse.duplicate_key", vy("version: 1\n" + jobY), vt("version = 1\n" + jobT), "", 2, 1},
	{"parse.alias_bomb", aliasBomb(), "", "", 0, 0},
	{"parse.limit", vy("x: " + strings.Repeat("[", 40) + strings.Repeat("]", 40) + "\n" + jobY), vt("x = " + strings.Repeat("[", 40) + strings.Repeat("]", 40) + "\n" + jobT), "", 0, 0},
	{"yaml.merge_key", vy("x:\n  <<: {a: 1}\n" + jobY), "", "", 3, 3},
	{"yaml.multi_document", vy(jobY + "---\nversion: 1\n"), "", "", 0, 0},
	{"yaml.tag", vy("name: !!str x\n" + jobY), "", "", 2, 7},
	{"parse.unknown_key", vy("nmae: x\n" + jobY), vt("nmae = 'x'\n" + jobT), "/nmae", 2, 1},
	{"parse.type", vy("env:\n  A: 0\n" + jobY), vt("[env]\nA = 0\n" + jobT), "/env/A", 3, 6},
	{"parse.required", vy("jobs:\n  a:\n    name: x\n"), vt("[jobs.a]\nname = 'x'\n"), "/jobs/a", 0, 0},
	{"parse.value", vy("defaults:\n  shell: zsh\n" + jobY), vt("[defaults]\nshell = 'zsh'\n" + jobT), "/defaults/shell", 3, 10},
	{"schema.version_missing", "name: x\n" + jobY, "name = 'x'\n" + jobT, "", 1, 1},
	{"schema.version_unsupported", "version: 2\n" + jobY, "version = 2\n" + jobT, "/version", 1, 10},
	{"pipeline.stem_invalid", "", "", "", 0, 0}, // set rule, see TestSetCodes
	{"pipeline.no_jobs", vy("jobs: {}\n"), vt("[jobs]\n"), "/jobs", 0, 0},
	{"job.key.invalid", vy("jobs:\n  Bad:\n    steps:\n      - run: x\n"), vt("[[jobs.Bad.steps]]\nrun = 'x'\n"), "/jobs/Bad", 3, 3},
	{"job.needs.unknown", vy("jobs:\n  a:\n    needs: [b]\n    steps:\n      - run: x\n"), vt("[jobs.a]\nneeds = ['b']\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/needs/0", 4, 13},
	{"job.needs.self", vy("jobs:\n  a:\n    needs: [a]\n    steps:\n      - run: x\n"), vt("[jobs.a]\nneeds = ['a']\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/needs/0", 4, 13},
	{"job.needs.cycle", vy("jobs:\n  a:\n    needs: [b]\n    steps:\n      - run: x\n  b:\n    needs: [a]\n    steps:\n      - run: x\n"), vt("[jobs.a]\nneeds = ['b']\n[[jobs.a.steps]]\nrun = 'x'\n[jobs.b]\nneeds = ['a']\n[[jobs.b.steps]]\nrun = 'x'\n"), "/jobs/a/needs/0", 4, 13},
	{"job.steps.empty", vy("jobs:\n  a:\n    steps: []\n"), vt("[jobs.a]\nsteps = []\n"), "/jobs/a/steps", 0, 0},
	{"trigger.schedule.limit", manySchedules(false), manySchedules(true), "/on/schedule/50", 0, 0},
	{"job.services.shell_executor", vy("jobs:\n  a:\n    executor: shell\n    services:\n      db:\n        image: postgres:16\n    steps:\n      - run: x\n"), vt("[jobs.a]\nexecutor = 'shell'\n[jobs.a.services.db]\nimage = 'postgres:16'\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/services", 6, 7},
	{"job.executor.invalid", vy("jobs:\n  a:\n    executor: vm\n    steps:\n      - run: x\n"), vt("[jobs.a]\nexecutor = 'vm'\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/executor", 4, 15},
	{"job.runner.invalid", vy("jobs:\n  a:\n    runner: ['bad label']\n    steps:\n      - run: x\n"), vt("[jobs.a]\nrunner = ['bad label']\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/runner/0", 0, 0},
	{"plan.too_many_jobs", manyJobs(), "", "/jobs", 0, 0},
	{"service.name.invalid", vy("jobs:\n  a:\n    services:\n      Pg:\n        image: pg\n    steps:\n      - run: x\n"), vt("[jobs.a.services.Pg]\nimage = 'pg'\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/services/Pg", 5, 7},
	{"retry.range", vy("jobs:\n  a:\n    retry: 9\n    steps:\n      - run: x\n"), vt("[jobs.a]\nretry = 9\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/retry", 0, 0},
	{"resources.invalid", vy("jobs:\n  a:\n    resources: {cpus: 100}\n    steps:\n      - run: x\n"), vt("[jobs.a.resources]\ncpus = 100\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/resources/cpus", 0, 0},
	{"checkout.depth.invalid", vy("jobs:\n  a:\n    checkout: {depth: -1}\n    steps:\n      - run: x\n"), vt("[jobs.a.checkout]\ndepth = -1\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/checkout/depth", 0, 0},
	{"matrix.empty_axis", vy("jobs:\n  a:\n    matrix:\n      go: []\n    steps:\n      - run: x\n"), vt("[jobs.a.matrix]\ngo = []\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/matrix/go", 5, 11},
	{"matrix.too_large", vy("jobs:\n  a:\n    matrix:\n      n: [" + nums(70) + "]\n    steps:\n      - run: x\n"), vt("[jobs.a.matrix]\nn = [" + nums(70) + "]\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/matrix", 0, 0},
	{"matrix.duplicate_value", vy("jobs:\n  a:\n    matrix:\n      go: ['1', '1']\n    steps:\n      - run: x\n"), vt("[jobs.a.matrix]\ngo = ['1', '1']\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/matrix/go/1", 0, 0},
	{"matrix.reserved_axis", vy("jobs:\n  a:\n    matrix:\n      Go: ['1']\n    steps:\n      - run: x\n"), vt("[jobs.a.matrix]\nGo = ['1']\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/matrix/Go", 5, 7},
	{"matrix.include.invalid", vy("jobs:\n  a:\n    matrix:\n      go: ['1']\n      exclude: [{os: x}]\n    steps:\n      - run: x\n"), vt("[jobs.a.matrix]\ngo = ['1']\nexclude = [{os = 'x'}]\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/matrix/exclude/0/os", 0, 0},
	{"trigger.glob.invalid", vy("on:\n  push:\n    branches: ['[abc']\n" + jobY), vt("[on.push]\nbranches = ['[abc']\n" + jobT), "/on/push/branches/0", 0, 0},
	{"trigger.cron.invalid", vy("on:\n  schedule:\n    - cron: '99 * * * *'\n" + jobY), vt("[[on.schedule]]\ncron = '99 * * * *'\n" + jobT), "/on/schedule/0/cron", 0, 0},
	{"trigger.cron.too_frequent", vy("on:\n  schedule:\n    - cron: '* * * * *'\n" + jobY), vt("[[on.schedule]]\ncron = '* * * * *'\n" + jobT), "/on/schedule/0/cron", 0, 0},
	{"trigger.timezone.unknown", vy("on:\n  schedule:\n    - cron: '0 4 * * 1'\n      timezone: Mars/Base\n" + jobY), vt("[[on.schedule]]\ncron = '0 4 * * 1'\ntimezone = 'Mars/Base'\n" + jobT), "/on/schedule/0/timezone", 0, 0},
	{"trigger.input.invalid", vy("on:\n  manual:\n    inputs:\n      c:\n        type: choice\n" + jobY), vt("[on.manual.inputs.c]\ntype = 'choice'\n" + jobT), "/on/manual/inputs/c/options", 0, 0},
	{"trigger.types.unknown", vy("on:\n  pull_request:\n    types: [closed]\n" + jobY), vt("[on.pull_request]\ntypes = ['closed']\n" + jobT), "/on/pull_request/types/0", 0, 0},
	{"trigger.webhook.secret_name", vy("on:\n  webhook:\n    secret: 'bad name'\n" + jobY), vt("[on.webhook]\nsecret = 'bad name'\n" + jobT), "/on/webhook/secret", 0, 0},
	{"duration.invalid", vy("defaults:\n  timeout: soon\n" + jobY), vt("[defaults]\ntimeout = 'soon'\n" + jobT), "/defaults/timeout", 3, 12},
	{"size.invalid", vy("jobs:\n  a:\n    resources: {memory: 12MB}\n    steps:\n      - run: x\n"), vt("[jobs.a.resources]\nmemory = '12MB'\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/resources/memory", 0, 0},
	{"env.name.invalid", vy("env:\n  1BAD: x\n" + jobY), vt("[env]\n'1BAD' = 'x'\n" + jobT), "/env/1BAD", 3, 3},
	{"env.name_reserved", vy("env:\n  CLAWHAMMER_X: x\n" + jobY), vt("[env]\nCLAWHAMMER_X = 'x'\n" + jobT), "/env/CLAWHAMMER_X", 3, 3},
	{"cache.key.required", vy("jobs:\n  a:\n    cache:\n      - key: ''\n        paths: [p]\n    steps:\n      - run: x\n"), vt("[[jobs.a.cache]]\nkey = ''\npaths = ['p']\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/cache/0/key", 0, 0},
	{"cache.paths.empty", vy("jobs:\n  a:\n    cache:\n      - key: k\n        paths: []\n    steps:\n      - run: x\n"), vt("[[jobs.a.cache]]\nkey = 'k'\npaths = []\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/cache/0/paths", 0, 0},
	{"artifact.name.duplicate", vy("jobs:\n  a:\n    artifacts:\n      - {name: n, paths: [p]}\n      - {name: n, paths: [q]}\n    steps:\n      - run: x\n"), vt("[[jobs.a.artifacts]]\nname = 'n'\npaths = ['p']\n[[jobs.a.artifacts]]\nname = 'n'\npaths = ['q']\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/artifacts/1/name", 0, 0},
	{"artifact.when.invalid", vy("jobs:\n  a:\n    artifacts:\n      - {name: n, paths: [p], when: never}\n    steps:\n      - run: x\n"), vt("[[jobs.a.artifacts]]\nname = 'n'\npaths = ['p']\nwhen = 'never'\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/artifacts/0/when", 0, 0},
	{"report.format.unknown", vy("jobs:\n  a:\n    reports:\n      - {format: xunit, path: r}\n    steps:\n      - run: x\n"), vt("[[jobs.a.reports]]\nformat = 'xunit'\npath = 'r'\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/reports/0/format", 0, 0},
	{"release.assets.invalid", vy("release:\n  assets: ['']\n" + jobY), vt("[release]\nassets = ['']\n" + jobT), "/release/assets/0", 0, 0},
	{"glob.invalid", vy("jobs:\n  a:\n    cache:\n      - key: k\n        paths: ['[x']\n    steps:\n      - run: x\n"), vt("[[jobs.a.cache]]\nkey = 'k'\npaths = ['[x']\n[[jobs.a.steps]]\nrun = 'x'\n"), "/jobs/a/cache/0/paths/0", 0, 0},
	{"expr.syntax", vy("name: ${ a == }\n" + jobY), vt("name = '${ a == }'\n" + jobT), "/name", 0, 0},
	{"expr.unknown_context", vy("name: ${ gt.x }\n" + jobY), vt("name = '${ gt.x }'\n" + jobT), "/name", 2, 10},
	{"expr.unknown_field", vy("name: ${ git.brnach }\n" + jobY), vt("name = '${ git.brnach }'\n" + jobT), "/name", 2, 14},
	{"expr.unknown_function", vy("name: ${ nope(1) }\n" + jobY), vt("name = '${ nope(1) }'\n" + jobT), "/name", 0, 0},
	{"expr.arity", vy("name: ${ contains(1) }\n" + jobY), vt("name = '${ contains(1) }'\n" + jobT), "/name", 0, 0},
	{"expr.type", vy("name: ${ 1 < 'a' }\n" + jobY), vt("name = \"${ 1 < 'a' }\"\n" + jobT), "/name", 0, 0},
	{"expr.secret_context", vy("name: ${ secrets.T }\n" + jobY), vt("name = '${ secrets.T }'\n" + jobT), "/name", 2, 10},
	{"expr.context_unavailable", vy("name: ${ matrix.x }\n" + jobY), vt("name = '${ matrix.x }'\n" + jobT), "/name", 0, 0},
	{"expr.job_not_needed", vy("jobs:\n  a:\n    steps:\n      - run: x\n  b:\n    when: jobs.a.outcome == 'success'\n    steps:\n      - run: x\n"), vt("[[jobs.a.steps]]\nrun = 'x'\n[jobs.b]\nwhen = \"jobs.a.outcome == 'success'\"\n[[jobs.b.steps]]\nrun = 'x'\n"), "/jobs/b/when", 0, 0},
	{"expr.status_function_context", vy("name: ${ success() }\n" + jobY), vt("name = '${ success() }'\n" + jobT), "/name", 0, 0},
	{"expr.limit", vy("name: ${ " + strings.Repeat("(", 40) + "1" + strings.Repeat(")", 40) + " }\n" + jobY), vt("name = '${ " + strings.Repeat("(", 40) + "1" + strings.Repeat(")", 40) + " }'\n" + jobT), "/name", 0, 0},
}

func aliasBomb() string {
	src := "version: 1\na: &a [x,x,x,x,x,x,x,x,x,x]\n"
	prev := "a"
	for i := 0; i < 6; i++ {
		n := string(rune('b' + i))
		src += n + ": &" + n + " [" + strings.TrimSuffix(strings.Repeat("*"+prev+",", 10), ",") + "]\n"
		prev = n
	}
	return src + jobY
}

func manyJobs() string {
	var b strings.Builder
	b.WriteString("version: 1\njobs:\n")
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&b, "  j%d:\n    matrix:\n      n: [%s]\n    steps:\n      - run: x\n", i, nums(60))
	}
	return b.String()
}

func nums(n int) string {
	var s []string
	for i := 0; i < n; i++ {
		s = append(s, fmt.Sprint(i))
	}
	return strings.Join(s, ", ")
}

func run1(ext, src string) *Result {
	return Files([]File{{Path: ".clawhammer/pipeline." + ext, Content: src}})[0]
}

func find(r *Result, code string) (found bool, ptr string, line, col int) {
	for _, d := range append(append([]parse.Diag{}, r.Errors...), r.Warnings...) {
		if d.Code == code {
			return true, d.Pointer, d.Line, d.Col
		}
	}
	return false, "", 0, 0
}

func TestEveryCodeHasFailingFixtures(t *testing.T) {
	covered := map[string]bool{}
	for _, f := range fixtures {
		if f.yaml == "" && f.toml == "" {
			continue
		}
		check := func(ext, src string) {
			ok, ptr, line, col := find(run1(ext, src), f.code)
			if !ok {
				t.Errorf("%s (%s): code not reported; got %v", f.code, ext, codesOf(run1(ext, src)))
				return
			}
			if f.ptr != "" && ptr != f.ptr {
				t.Errorf("%s (%s): pointer %q, want %q", f.code, ext, ptr, f.ptr)
			}
			if ext == "yaml" && f.line != 0 && (line != f.line || col != f.col) {
				t.Errorf("%s (yaml): at %d:%d, want %d:%d", f.code, line, col, f.line, f.col)
			}
		}
		if f.yaml != "" {
			check("yaml", f.yaml)
		}
		if f.toml != "" {
			check("toml", f.toml)
		}
		covered[f.code] = true
	}
	for _, c := range setCodes {
		covered[c] = true
	}
	for _, c := range warnCodes {
		covered[c] = true
	}
	for _, c := range Catalogue {
		if !covered[c.Code] {
			t.Errorf("%s has no fixture", c.Code)
		}
	}
}

func codesOf(r *Result) []string {
	var c []string
	for _, d := range r.Errors {
		c = append(c, d.Code)
	}
	return c
}

var setCodes = []string{"pipeline.duplicate", "pipeline.name_duplicate", "pipeline.stem_invalid", "pipeline.too_many"}
var warnCodes = []string{"matrix.exclude_no_match", "release.no_tag_trigger", "release.assets.unknown_artifact", "expr.missing_space", "job.unreachable_when", "step.empty_run", "pipeline.no_triggers"}

func TestWarningCodes(t *testing.T) {
	cases := map[string]string{
		"matrix.exclude_no_match":         vy("jobs:\n  a:\n    matrix:\n      go: ['1']\n      exclude: [{go: '2'}]\n    steps:\n      - run: x\n"),
		"release.assets.unknown_artifact": vy("on:\n  push:\n    tags: [\"v*\"]\nrelease:\n  assets: [\"nope/*.zip\"]\n" + jobY),
		"release.no_tag_trigger":          vy("on:\n  push:\n    branches: [main]\nrelease:\n  assets: ['a']\n" + jobY),
		"expr.missing_space":              vy("jobs:\n  a:\n    steps:\n      - run: echo ${git.tag}\n"),
		"job.unreachable_when":            vy("jobs:\n  a:\n    when: 'false'\n    steps:\n      - run: x\n"),
		"step.empty_run":                  vy("jobs:\n  a:\n    steps:\n      - run: ' '\n"),
		"pipeline.no_triggers":            vy(jobY),
	}
	for code, src := range cases {
		r := run1("yaml", src)
		ok, _, _, _ := find(r, code)
		if !ok || len(r.Errors) != 0 && code != "release.no_tag_trigger" {
			t.Errorf("%s: %+v / %+v", code, r.Warnings, r.Errors)
		}
		for _, w := range r.Warnings {
			if w.Code == code && code != "pipeline.no_triggers" && w.Severity != "warning" {
				t.Errorf("%s severity %s", code, w.Severity)
			}
		}
	}
}

func TestSetCodes(t *testing.T) {
	body := yamlBody()
	files := []File{{Path: ".clawhammer/pipelines/Bad_Stem.yaml", Content: body}}
	for i := 0; i < 65; i++ {
		files = append(files, File{Path: fmt.Sprintf(".clawhammer/pipelines/p%d.yaml", i), Content: "version: 1\nname: n" + fmt.Sprint(i) + "\n" + jobY})
	}
	rs := Files(files)
	if ok, _, _, _ := find(rs[0], "pipeline.stem_invalid"); !ok {
		t.Error("stem_invalid")
	}
	if ok, _, _, _ := find(rs[len(rs)-1], "pipeline.too_many"); !ok {
		t.Error("too_many")
	}
}

func yamlBody() string { return "version: 1\n" + jobY }

var update = flag.Bool("update-docs", false, "rewrite docs/reference/error-codes.md")

func TestErrorCodesDoc(t *testing.T) {
	var b strings.Builder
	b.WriteString("---\ntitle: \"Pipeline validation codes\"\n---\n\n<!-- generated from internal/pipeline/validate/catalogue.go; do not edit -->\n\nErrors fail validation and turn the commit status red; warnings and notes do not.\n")
	group := ""
	rows := append([]CodeInfo{}, Catalogue...)
	sort.SliceStable(rows, func(i, j int) bool { return false })
	for _, c := range rows {
		if c.Group != group {
			group = c.Group
			fmt.Fprintf(&b, "\n## %s\n\n| Code | Severity | Meaning |\n|---|---|---|\n", group)
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", c.Code, c.Severity, c.Summary)
	}
	const path = "../../../docs/src/content/docs/reference/pipeline-validation-codes.md"
	if *update {
		if err := os.MkdirAll("../../../docs/src/content/docs/reference", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != b.String() {
		t.Fatal("pipeline-validation-codes.md is stale: run `go test ./internal/pipeline/validate -run ErrorCodesDoc -update-docs`")
	}
}

func TestCatalogueHasNoDuplicates(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range Catalogue {
		if seen[c.Code] {
			t.Errorf("duplicate %s", c.Code)
		}
		seen[c.Code] = true
	}
}

// The release.assets glob form <artifact>/<path> in YAML and TOML.
func TestReleaseAssetGlobForms(t *testing.T) {
	artY := "jobs:\n  pack:\n    steps:\n      - run: x\n    artifacts:\n      - name: packages\n        paths: [dist/*]\n"
	artT := "[[jobs.pack.steps]]\nrun = \"x\"\n[[jobs.pack.artifacts]]\nname = \"packages\"\npaths = [\"dist/*\"]\n"
	okY := vy("on:\n  push:\n    tags: [\"v*\"]\nrelease:\n  assets: [\"packages/*.tar.gz\", \"packages/**\"]\n" + artY)
	okT := vt("[on.push]\ntags = [\"v*\"]\n[release]\nassets = [\"packages/*.tar.gz\", \"packages/**\"]\n" + artT)
	for ext, src := range map[string]string{"yaml": okY, "toml": okT} {
		r := run1(ext, src)
		if len(r.Errors) != 0 || len(r.Warnings) != 0 {
			t.Errorf("%s: valid forms must be clean: %+v %+v", ext, r.Errors, r.Warnings)
		}
	}
	badY := vy("on:\n  push:\n    tags: [\"v*\"]\nrelease:\n  assets: [\"*.tar.gz\"]\n" + artY)
	badT := vt("[on.push]\ntags = [\"v*\"]\n[release]\nassets = [\"*.tar.gz\"]\n" + artT)
	for ext, src := range map[string]string{"yaml": badY, "toml": badT} {
		if ok, _, _, _ := find(run1(ext, src), "release.assets.invalid"); !ok {
			t.Errorf("%s: a glob without a slash is release.assets.invalid", ext)
		}
	}
}
