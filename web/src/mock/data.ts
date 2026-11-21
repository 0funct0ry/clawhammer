/**
 * Typed mock data for the M1 shell, ported from internal-docs/MOCKUP.html.
 * Later milestones replace each export with real API data.
 */

export interface Person { name: string; color?: string; agent?: boolean; client?: string; model?: string; sponsor?: string; tier?: "act" | "suggest"; paused?: boolean }
export type PersonKey = keyof typeof P;
export type Status = "ok" | "err" | "run" | "warn" | "q" | "skip" | "open" | "pr" | "draft";

export const P = {
  daniel: { name: "Daniel Brooks", color: "#3E7BD6" },
  sarah: { name: "Sarah Mitchell", color: "#2E8F63" },
  tom: { name: "Tom Reed", color: "#C2603A" },
  emily: { name: "Emily Carter", color: "#B8457E" },
  james: { name: "James Walker", color: "#5A7A2E" },
  scout: { name: "scout", agent: true, client: "claude-code", model: "anthropic / claude-opus-5-5", sponsor: "daniel", tier: "act" },
  fixer: { name: "fixer", agent: true, client: "codex", model: "openai / codex", sponsor: "sarah", tier: "suggest" },
  warden: { name: "warden", agent: true, client: "custom", model: "self-hosted / local", sponsor: "tom", tier: "suggest", paused: true },
} satisfies Record<string, Person>;

export const person = (k: string): Person | undefined => (P as Record<string, Person>)[k];
export const me = "daniel" as const;
export const ORG = "northwind";
export const REPO = "atlas-api";
export const repoBase = `/${ORG}/${REPO}`;

export interface Repo { n: string; d: string; lang: string; vis: "private" | "internal" | "public"; up: string; st: Status }
export const REPOS: Repo[] = [
  { n: "atlas-api", d: "Core HTTP API and background workers", lang: "Go", vis: "private", up: "4 min ago", st: "run" },
  { n: "orbit-web", d: "Customer-facing web app", lang: "TypeScript", vis: "internal", up: "1 h ago", st: "ok" },
  { n: "harbor-cli", d: "Command-line client for Harbor", lang: "Rust", vis: "public", up: "yesterday", st: "ok" },
  { n: "infra", d: "Terraform and deployment manifests", lang: "HCL", vis: "private", up: "3 days ago", st: "err" },
  { n: "docs-site", d: "Product documentation", lang: "Markdown", vis: "public", up: "last week", st: "ok" },
];
export const TEAMS = ["backend", "platform"];

export interface Issue { n: number; t: string; l: string[]; by: PersonKey; as: PersonKey | null; c: number; age: string; lease?: PersonKey; plan?: string }
export const ISSUES: Issue[] = [
  { n: 42, t: "Retry backoff makes one attempt fewer than max_attempts", l: ["bug", "backend"], by: "tom", as: "scout", c: 7, age: "2 h ago", lease: "scout", plan: "approved" },
  { n: 51, t: "Rate limiter ignores per-token overrides", l: ["bug"], by: "sarah", as: "fixer", c: 3, age: "5 h ago", lease: "fixer", plan: "proposed" },
  { n: 49, t: "Expose queue depth in /metrics", l: ["enhancement", "observability"], by: "daniel", as: "emily", c: 2, age: "yesterday" },
  { n: 47, t: "Document the webhook signature header", l: ["docs"], by: "emily", as: null, c: 0, age: "2 days ago" },
  { n: 44, t: "Flaky: TestWorkerShutdown under -race", l: ["flaky", "ci"], by: "james", as: "tom", c: 5, age: "3 days ago" },
  { n: 39, t: "Move config loading to a single package", l: ["refactor"], by: "daniel", as: null, c: 1, age: "last week" },
];
export const LBL: Record<string, string> = { bug: "#C9473F", backend: "#2F64C8", enhancement: "#23804A", observability: "#7A5BC8", docs: "#8A6D12", flaky: "#B4612A", ci: "#55708F", refactor: "#647081" };

export interface Pull { n: number; t: string; by: PersonKey; br: string; st: Status; rv: string; age: string; agent?: boolean; draft?: boolean }
export const PULLS: Pull[] = [
  { n: 57, t: "Fix retry backoff off-by-one and cover zero attempts", by: "scout", br: "agent/scout/42-retry-backoff", st: "run", rv: "review requested", age: "40 min ago", agent: true },
  { n: 56, t: "Add queue depth gauge", by: "emily", br: "metrics-queue-depth", st: "ok", rv: "approved", age: "3 h ago" },
  { n: 55, t: "Draft: per-token rate limit overrides", by: "fixer", br: "agent/fixer/51-token-overrides", st: "ok", rv: "draft", age: "5 h ago", agent: true, draft: true },
  { n: 53, t: "Bump golang.org/x/net to v0.31.0", by: "tom", br: "deps-x-net", st: "err", rv: "changes requested", age: "yesterday" },
];

export interface RunRow { n: number; p: string; br: string; tr: string; by: string; st: Status; dur: string; age: string }
export const RUNS: RunRow[] = [
  { n: 318, p: "ci", br: "agent/scout/42-retry-backoff", tr: "pull_request", by: "scout", st: "run", dur: "2m 41s", age: "running" },
  { n: 317, p: "ci", br: "metrics-queue-depth", tr: "pull_request", by: "emily", st: "ok", dur: "3m 02s", age: "3 h ago" },
  { n: 316, p: "ci", br: "main", tr: "push", by: "daniel", st: "ok", dur: "3m 15s", age: "4 h ago" },
  { n: 315, p: "release", br: "main", tr: "schedule", by: "schedule", st: "ok", dur: "1m 12s", age: "today 04:00" },
  { n: 314, p: "ci", br: "deps-x-net", tr: "pull_request", by: "tom", st: "err", dur: "2m 50s", age: "yesterday" },
  { n: 313, p: "ci", br: "agent/fixer/51-token-overrides", tr: "agent", by: "fixer", st: "ok", dur: "2m 58s", age: "yesterday" },
];

export interface Lease { k: "issue" | "path" | "branch"; t: string; h: PersonKey; p: string; left: number; ttl: number }
export const LEASES: Lease[] = [
  { k: "issue", t: "#42", h: "scout", p: "Fix retry backoff", left: 18 * 60 + 12, ttl: 1800 },
  { k: "path", t: "internal/retry/**", h: "scout", p: "Plan scope for #42", left: 18 * 60 + 12, ttl: 1800 },
  { k: "issue", t: "#51", h: "fixer", p: "Token overrides", left: 7 * 60 + 40, ttl: 1800 },
  { k: "branch", t: "release/1.4", h: "daniel", p: "Cutting 1.4.0", left: 52 * 60, ttl: 3600 },
];

export const TREE: [kind: "d" | "f", name: string, msg: string, age: string][] = [
  ["d", ".clawhammer", "Add release Pipeline (TOML)", "2 weeks"], ["d", "cmd", "Wire worker pool size flag", "5 days"],
  ["d", "internal", "Merge #54: tidy worker shutdown", "4 h"], ["d", "migrations", "Add idempotency keys table", "last month"],
  ["f", "AGENTS.md", "Document test commands for agents", "3 days"], ["f", "Dockerfile", "Pin alpine 3.20", "2 weeks"],
  ["f", "README.md", "Describe make targets", "last month"], ["f", "go.mod", "Bump x/net", "yesterday"], ["f", "Makefile", "Add race target", "5 days"],
];

export const COMMITS: [sha: string, msg: string, author: PersonKey, when: string, verified: boolean, agent: boolean][] = [
  ["a91f0c2", "Merge #54: tidy worker shutdown", "daniel", "4 h ago", true, false],
  ["77c3e10", "Close idle connections before drain", "tom", "5 h ago", true, false],
  ["5be2a94", "Add idempotency keys table", "scout", "yesterday", true, true],
  ["0d4417f", "Bump golang.org/x/net to v0.30.0", "tom", "2 days ago", false, false],
  ["e19b2c3", "Expose worker pool size flag", "emily", "5 days ago", true, false],
];
export const BRANCHES = [
  { name: "main", ahead: 0, behind: 0, protected: true }, { name: "agent/scout/42-retry-backoff", ahead: 2, behind: 0, protected: false },
  { name: "metrics-queue-depth", ahead: 3, behind: 1, protected: false }, { name: "release/1.4", ahead: 0, behind: 6, protected: true },
];
export const TAGS = [{ name: "v0.9.0", ago: "3 days ago" }, { name: "v0.8.2", ago: "3 weeks ago" }];

export const GO_SRC = `package retry

import (
	"context"
	"time"
)

// Backoff retries fn until it succeeds or MaxAttempts is reached.
type Backoff struct {
	MaxAttempts int
	Base        time.Duration
}

func (b Backoff) Do(ctx context.Context, fn func() error) error {
	var err error
	for attempt := 1; attempt < b.MaxAttempts; attempt++ {
		if err = fn(); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(b.Base << attempt):
		}
	}
	return err
}`;

export type DiffRow = [kind: "h" | " " | "a" | "d", oldNo: number | "", newNo: number | "", text: string];
export const DIFF1: DiffRow[] = [["h","","","@@ -13,14 +13,20 @@ type Backoff struct {"],[" ",13,13,""],["a","",14,"// Do calls fn up to MaxAttempts times, and always at least once."],["a","",15,"// MaxAttempts <= 1 means a single attempt with no retry."],[" ",14,16,"func (b Backoff) Do(ctx context.Context, fn func() error) error {"],[" ",15,17,"\tvar err error"],["d",16,"","\tfor attempt := 1; attempt <w>< b.MaxAttempts</w>; attempt++ {"],["a","",18,"\tattempts := max(b.MaxAttempts, 1)"],["a","",19,"\tfor attempt := 0; attempt <w>< attempts</w>; attempt++ {"],[" ",17,20,"\t\tif err = fn(); err == nil {"],[" ",18,21,"\t\t\treturn nil"],[" ",19,22,"\t\t}"],["a","",23,"\t\tif attempt == attempts-1 {"],["a","",24,"\t\t\tbreak"],["a","",25,"\t\t}"],[" ",20,26,"\t\tselect {"]];
export const DIFF2: DiffRow[] = [["h","","","@@ -1,12 +1,24 @@ package retry"],[" ",1,1,"package retry"],[" ",2,2,""],["a","",3,"import ("],["a","",4,"\t\"slices\""],["a","",5,"\t\"testing\""],["a","",6,")"],["a","",7,""],["a","",8,"func TestBackoffAttempts(t *testing.T) {"],["a","",9,"\tfor _, tc := range []struct{ max, want int }{{0, 1}, {1, 1}, {3, 3}, {5, 5}} {"],["a","",10,"\t\tcalls := 0"],["a","",11,"\t\terrs := slices.Repeat([]error{errTemp}, 10)"]];

export type TrajKind = "note" | "thought" | "tool_call" | "edit" | "command" | "test";
export const TRAJ: [ms: number, kind: TrajKind, title: string, body: string, failed?: boolean][] = [
  [0, "note", "Read issue #42, AGENTS.md and Plan r2", ""],
  [4120, "tool_call", "file_read internal/retry/backoff.go (1–40)", '{"lines":[1,40]}'],
  [6200, "thought", "Loop starts at 1 with < so MaxAttempts=3 gives 2 calls.", "Off-by-one confirmed. Write failing table test first per AGENTS.md."],
  [9030, "edit", "modify internal/retry/backoff_test.go (+18)", "table cases 0,1,3,5"],
  [12880, "command", "go test ./internal/retry/...", "exit 1, 2.3 s\n--- FAIL: TestBackoffAttempts/max=3 (want 3, got 2)"],
  [15200, "test", "3 failed, 1 passed (expected: red first)", "", true],
  [21400, "edit", "modify internal/retry/backoff.go (+7 −2)", "attempts := max(b.MaxAttempts, 1)"],
  [26110, "command", "go test ./internal/retry/...", "exit 0, 2.1 s"],
  [27050, "test", "4 passed", ""],
  [30410, "tool_call", "lease_renew #42 (+30m)", '{"lease":"#42","ttl":"30m"}'],
  [33220, "command", "git push origin agent/scout/42-retry-backoff", "accepted: 2 commits, Generated-by trailer ok, within Plan scope"],
  [35900, "tool_call", "pr_create base=main draft=false", "#57"],
  [251000, "tool_call", "run_failures ci #318", "1 failure: backoff_test.go:11 undefined: slices.Repeat (go 1.22)"],
];

export type LogLine = [cls: "" | "step" | "dim" | "e" | "g" | "y", text: string];
export const LOG23: LogLine[] = [["step","▸ Prepare Sandbox"],["dim","pull golang:1.23-alpine (cached)"],["dim","network cwh-job-01JDQ… created; service postgres healthy in 3.1s"],["dim","clone northwind/atlas-api @ c41d9a0 (depth 1)"],["dim","cache restore gomod-6f2c… hit (41 MB)"],["step","▸ unit tests"],["","$ go test -json  ./... > test.json"],["","ok   atlas/internal/auth      0.412s"],["","ok   atlas/internal/config    0.118s"],["","ok   atlas/internal/httpx     0.954s"],["","ok   atlas/internal/idem      1.207s"],["","ok   atlas/internal/queue     2.331s"],["y","--- SKIP: TestQueueSoak (needs -long)"],["","ok   atlas/internal/ratelimit 0.802s"],["g","ok   atlas/internal/retry     0.233s"],["","ok   atlas/internal/service   3.120s"],["","ok   atlas/internal/worker    1.889s"],["step","▸ Collect reports"],["dim","report go-test-json test.json: 312 passed, 1 skipped"],["dim","artifact test-report-1.23 (84 KB) uploaded"],["g","✓ Job succeeded in 2m 07s"]];
export const LOG22: LogLine[] = [["step","▸ Prepare Sandbox"],["dim","pull golang:1.22-alpine (cached)"],["dim","clone northwind/atlas-api @ c41d9a0"],["step","▸ unit tests"],["","$ go test -json  ./... > test.json"],["e","# atlas/internal/retry [atlas/internal/retry.test]"],["e","internal/retry/backoff_test.go:11:18: undefined: slices.Repeat"],["e","FAIL atlas/internal/retry [build failed]"],["","ok   atlas/internal/service   3.402s"],["e","✗ step exited with code 1"],["step","▸ Collect reports"],["dim","report go-test-json: 1 failure extracted (see Failures)"],["e","✗ Job failed in 1m 04s"]];
export const LOGLINT: LogLine[] = [["step","▸ vet"],["","$ go vet ./..."],["step","▸ staticcheck"],["","$ staticcheck -f sarif ./... > staticcheck.sarif"],["dim","report sarif: 0 results"],["g","✓ Job succeeded in 38s"]];

export const PIPELINE_YAML = `version: 1
name: ci

on:
  push:
    branches: [main, "release/*"]
  pull_request:
    branches: [main]

defaults:
  image: golang:1.23-alpine
  timeout: 20m

jobs:
  lint:
    steps:
      - run: go vet ./...
      - run: staticcheck -f sarif ./... > staticcheck.sarif
    reports:
      - format: sarif
        path: staticcheck.sarif

  test:
    needs: [lint]
    name: test (go \${ matrix.go })
    image: golang:\${ matrix.go }-alpine
    matrix:
      go: ["1.22", "1.23"]
    services:
      postgres:
        image: postgres:16-alpine
        env:
          POSTGRES_PASSWORD: test
    steps:
      - name: unit tests
        run: go test -json ./... > test.json
    reports:
      - format: go-test-json
        path: test.json

  build:
    needs: [test]
    when: git.branch == "main"
    steps:
      - run: go build -trimpath -o dist/app ./cmd/app
`;
export const PIPELINE_TOML = `version = 1
name = "ci"

[on.push]
branches = ["main", "release/*"]

[on.pull_request]
branches = ["main"]

[defaults]
image = "golang:1.23-alpine"
timeout = "20m"

[[jobs.lint.steps]]
run = "go vet ./..."

[[jobs.lint.steps]]
run = "staticcheck -f sarif ./... > staticcheck.sarif"

[[jobs.lint.reports]]
format = "sarif"
path = "staticcheck.sarif"

[jobs.test]
needs = ["lint"]
name = "test (go \${ matrix.go })"
image = "golang:\${ matrix.go }-alpine"

[jobs.test.matrix]
go = ["1.22", "1.23"]

[jobs.test.services.postgres]
image = "postgres:16-alpine"
env = { POSTGRES_PASSWORD = "test" }

[[jobs.test.steps]]
name = "unit tests"
run = "go test -json ./... > test.json"

[[jobs.test.reports]]
format = "go-test-json"
path = "test.json"

[jobs.build]
needs = ["test"]
when = 'git.branch == "main"'

[[jobs.build.steps]]
run = "go build -trimpath -o dist/app ./cmd/app"
`;
export const POLICY_TOML = `tier = "act"

[branches]
own_prefix = "agent/{agent}/"
push_allow = ["agent/**", "fix/**"]

[paths]
allow     = ["src/**", "internal/**", "tests/**", "docs/**"]
protected = [".clawhammer/**", "Dockerfile", "go.mod", "**/*.lock", "AGENTS.md"]
deny      = ["deploy/prod/**", "**/*.pem"]

[require]
plan_before_code = true
issue_lease = true
generated_by_trailer = true
human_approval_on_merge = true

[merge]
allowed = true
strategies = ["squash"]
max_changed_lines = 400

[quota]
api_calls_per_hour = 3000
pushes_per_hour = 30
runner_minutes_per_day = 120

[[overrides]]
agents = ["fixer", "warden"]
tier = "suggest"`;
export const POL = { allow: ["src/**", "internal/**", "tests/**", "docs/**"], protected: [".clawhammer/**", "Dockerfile", "go.mod", "**/*.lock", "AGENTS.md"], deny: ["deploy/prod/**", "**/*.pem"] };

export const FAILURE_BUNDLE = { schema: "clawhammer.failures/v1", run: { number: 318, sha: "c41d9a0" }, job: { key: "test", matrix: { go: "1.22" }, exit_code: 1 }, summary: { failed: 1 }, failures: [{ tool: "go-test", severity: "error", path: "internal/retry/backoff_test.go", line: 11, message: "undefined: slices.Repeat", fingerprint: "go-build:retry:slices.Repeat" }], log_ref: { lines: [6, 8] } };
