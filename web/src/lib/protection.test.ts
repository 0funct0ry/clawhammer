import { EMPTY_RULES, summarize } from "./protection";

it("summarizes the enabled rules", () => {
  expect(summarize({ ...EMPTY_RULES, require_pr: true, required_approvals: 1, require_signed_commits: true, required_checks: ["ci/test"] }))
    .toBe("require Pull Request, 1 approval, signed commits, required check ci/test");
});

it("says so when a rule restricts nothing", () => {
  expect(summarize(EMPTY_RULES)).toBe("no restrictions");
});
