import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody, sha } from "./browseScreens.fixtures";
import { RepoBlame } from "./RepoBlame";

it("renders blame groups with a link back to the file", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    "GET /api/v1/repos/bob/atlas-api/blame/main/a.go": { body: { ref: "main", sha, path: "a.go", groups: [{ sha, subject: "init", author: "Ann", when: "2026-01-01T00:00:00Z", start: 1, lines: ["line one"] }] } },
  });
  render(<Router><RepoBlame owner="bob" repo="atlas-api" rest="main/a.go" /></Router>);
  expect(await screen.findByText("line one")).toBeInTheDocument();
  expect(screen.getByRole("radio", { name: "Blame" })).toBeChecked();
  expect(screen.getByRole("link", { name: "Permalink" })).toHaveAttribute("href", `/bob/atlas-api/blob/${sha}/a.go`);
});
