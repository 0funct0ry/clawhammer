import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody, sha } from "./browseScreens.fixtures";
import { RepoBranches } from "./RepoBranches";

const commit = { sha, subject: "tip", author: "Ann", when: "2026-01-01T00:00:00Z" };

it("lists branches with ahead/behind and a compare link", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    "GET /api/v1/repos/bob/atlas-api/refs/branches": { body: { items: [
      { name: "main", kind: "branch", sha, default: true, commit, ahead: 0, behind: 0 },
      { name: "feature", kind: "branch", sha, commit, ahead: 2, behind: 1 }] } },
  });
  render(<Router><RepoBranches owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("default")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "2 / 1" })).toHaveAttribute("href", "/bob/atlas-api/compare/main...feature");
});

it("tells you how to create the first tag", async () => {
  mockFetch({ "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/refs/tags": { body: { items: [] } } });
  render(<Router><RepoBranches owner="bob" repo="atlas-api" kind="tags" /></Router>);
  expect(await screen.findByText(/No tags yet/)).toBeInTheDocument();
});
