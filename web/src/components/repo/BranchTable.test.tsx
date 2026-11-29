import { render, screen } from "@testing-library/react";
import { Router } from "../../router/Router";
import { BranchTable } from "./BranchTable";

const row = (name: string, over = {}) => ({ name, kind: "branch" as const, sha: "abcdef1234", ahead: 1, behind: 0, commit: { author: "bob", when: "2026-01-01T00:00:00Z" } as never, ...over });

it("shows the check status of each branch tip and the New Pull Request link", () => {
  render(<Router><BranchTable base="/o/r" def="main" rows={[row("feat", { status: "failure" }), row("other")]} canWrite={false} onRename={() => {}} onDelete={() => {}} /></Router>);
  expect(screen.getAllByTitle("Checks failed")).toHaveLength(1);
  expect(screen.getAllByRole("link", { name: "New Pull Request" })[0]).toHaveAttribute("href", "/o/r/compare/main...feat");
});
