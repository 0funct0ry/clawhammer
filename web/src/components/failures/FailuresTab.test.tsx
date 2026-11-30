import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { axe } from "vitest-axe";
import { FailuresTab } from "./FailuresTab";
import type { FailureEntry, RunBundle } from "../../lib/failures";

const e = (o: Partial<FailureEntry>): FailureEntry => ({ tool: "t", severity: "error", kind: "lint", message: "m", fingerprint: Math.random().toString(), first_seen_run: 5, ...o });
const bundle: RunBundle = { schema: "clawhammer.failures/v1", run: { id: "r", number: 5, sha: "abc", ref: "refs/heads/x" }, summary: { failed: 3, errors: 2, warnings: 1, notes: 0, truncated: 0 },
  jobs: [
    { key: "test", job_id: "j1", conclusion: "failure", exit_code: 1, summary: { failed: 2, errors: 2, warnings: 0, notes: 0, truncated: 0 },
      failures: [e({ path: "a.go", message: "first" }), e({ path: "b.go", message: "second", first_seen_run: 2 }), e({ path: "b.go", message: "third", severity: "warning" })] },
    { key: "lint", job_id: "j2", conclusion: "failure", exit_code: 1, summary: { failed: 1, errors: 1, warnings: 0, notes: 0, truncated: 0 }, failures: [e({ message: "nopath" })] },
  ] };

it("groups by file with Other last", () => {
  render(<FailuresTab bundle={bundle} owner="o" repo="r" />);
  const heads = screen.getAllByRole("heading", { level: 3 }).map((h) => h.textContent);
  expect(heads[0]).toMatch(/^a\.go|^b\.go/);
  expect(heads[heads.length - 1]).toMatch(/^Other/);
  expect(screen.getByText("4 findings")).toBeInTheDocument();
});
it("filters to new findings and by Job", async () => {
  const u = userEvent.setup();
  render(<FailuresTab bundle={bundle} owner="o" repo="r" />);
  await u.click(screen.getByRole("button", { name: "Show only new" }));
  expect(screen.getByText("3 findings")).toBeInTheDocument();
  expect(screen.queryByText("second")).toBeNull();
  await u.click(screen.getByRole("button", { name: /Filter by Job/ }));
  await u.click(screen.getByRole("menuitemcheckbox", { name: "lint" }));
  expect(screen.getByText("1 finding")).toBeInTheDocument();
});
it("is accessible", async () => {
  const { container } = render(<FailuresTab bundle={bundle} owner="o" repo="r" />);
  expect(await axe(container)).toHaveNoViolations();
});
