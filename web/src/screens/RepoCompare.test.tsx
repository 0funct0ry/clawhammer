import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { person, repoBody, sha } from "./browseScreens.fixtures";
import { RepoCompare } from "./RepoCompare";

it("shows ahead/behind, the commits and a disabled Open Pull Request", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    "GET /api/v1/repos/bob/atlas-api/compare/main...feature": { body: { base: "main", head: "feature", base_sha: sha, head_sha: sha, ahead: 1, behind: 0, commits: [{ sha, subject: "feature work", author: person, committer: person, parents: [], signed: false }], files: [] } },
  });
  render(<Router><RepoCompare owner="bob" repo="atlas-api" range="main...feature" /></Router>);
  expect(await screen.findByText("feature work")).toBeInTheDocument();
  expect(screen.getByText("1 ahead")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Open Pull Request" })).toBeDisabled();
});
