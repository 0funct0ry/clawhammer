import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody, sha } from "./browseScreens.fixtures";
import { RepoTree } from "./RepoTree";

it("shows the Agent context card and a missing-ref error", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api/tree/": { body: { ref: "main", kind: "branch", sha, path: "", entries: [], agents: { path: "AGENTS.md", preview: "make test", lines: 1 } } },
    "GET /api/v1/repos/bob/atlas-api/tree/nope": { status: 404, body: { rule: "repo.ref_not_found", detail: "no ref" } },
  });
  const { unmount } = render(<Router><RepoTree data={repoBody as never} rest="" /></Router>);
  expect(await screen.findByText("make test")).toBeInTheDocument();
  expect(screen.getByText("This directory is empty.")).toBeInTheDocument();
  unmount();
  render(<Router><RepoTree data={repoBody as never} rest="nope" /></Router>);
  expect(await screen.findByText("repo.ref_not_found")).toBeInTheDocument();
});
