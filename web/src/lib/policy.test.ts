import { explain, globMatch } from "./policy";

it("matches globs", () => {
  expect(globMatch("internal/**", "internal/retry/backoff.go")).toBe(true);
  expect(globMatch("**/*.pem", "keys/a.pem")).toBe(true);
  expect(globMatch("Dockerfile", "Dockerfile")).toBe(true);
  expect(globMatch(".clawhammer/**", "src/x")).toBe(false);
});

it("explains the mockup's default example", () => {
  const r = explain("scout", "fix/retry", "internal/retry/backoff.go, Dockerfile, deploy/prod/app.yaml, scripts/seed.sh").rows.map((x) => x.rule);
  expect(r).toEqual(["policy.path.allow", "policy.path.protected", "policy.path.deny", "policy.path.default_closed"]);
  expect(explain("fixer", "fix/retry", "src/a.go").rows[0].rule).toBe("policy.branch");
  expect(explain("scout", "main", "src/a.go").rows[0].rule).toBe("protection.require_pr");
});
