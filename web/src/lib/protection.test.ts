import { blocks, EMPTY_RULES, summarize } from "./protection";

it("summarizes the enabled rules", () => {
  expect(summarize({ ...EMPTY_RULES, require_pr: true, required_approvals: 1, require_signed_commits: true, required_checks: ["ci/test"] }))
    .toBe("require Pull Request, 1 approval, signed commits, required check ci/test");
});

it("says so when a rule restricts nothing", () => {
  expect(summarize(EMPTY_RULES)).toBe("no restrictions");
});


it("lists what a rule blocks, leaving merge requirements out for tags", () => {
  const rules = { ...EMPTY_RULES, require_pr: true, required_approvals: 2, block_force_push: true, required_checks: ["ci/test"] };
  const b = blocks(rules, "branch");
  expect(b).toContain("Force pushes that rewrite history");
  expect(b).toContain("Merging with fewer than 2 approvals");
  expect(b).toContain("Merging before check ci/test passes");
  expect(blocks(rules, "tag")).toEqual(["Force pushes that rewrite history"]);
  expect(blocks(EMPTY_RULES, "branch")).toEqual([]);
});
