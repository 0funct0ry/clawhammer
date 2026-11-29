import { render, screen } from "@testing-library/react";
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
