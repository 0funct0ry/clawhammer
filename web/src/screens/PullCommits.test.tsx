import { render, screen } from "@testing-library/react";
import { setShowAgents } from "../lib/agentFeatures";
import type { CommitDoc } from "../lib/browse";
import { Router } from "../router/Router";
import { PullCommits } from "./PullCommits";
import { compareDoc } from "./pulls.fixtures";

it("lists commits linking to their pages", () => {
  render(<Router><PullCommits owner="bob" repo="atlas-api" commits={compareDoc.commits as never} /></Router>);
  expect(screen.getByText("add retry")).toBeInTheDocument();
  expect(screen.getByRole("link")).toHaveAttribute("href", "/bob/atlas-api/commit/aaaaaaa1111");
});

it("shows an empty state", () => {
  render(<Router><PullCommits owner="bob" repo="atlas-api" commits={[]} /></Router>);
  expect(screen.getByText("No commits.")).toBeInTheDocument();
});

it("shows each commit's check status", () => {
  const commits = [{ ...compareDoc.commits[0], status: "success" }] as never;
  render(<Router><PullCommits owner="bob" repo="atlas-api" commits={commits} /></Router>);
  expect(screen.getByTitle("Checks passed")).toBeInTheDocument();
});

it("shows the agent badge for a Generated-by commit when agent features are on", () => {
  setShowAgents(true);
  const c = { sha: "a".repeat(40), subject: "s", author: { name: "Ann", when: "2026-01-01T00:00:00Z" }, generated_by: "scout (x/y)" } as unknown as CommitDoc;
  const { container } = render(<Router><PullCommits owner="o" repo="r" commits={[c]} /></Router>);
  expect(container.querySelector(".agentchip")).toBeTruthy();
});
