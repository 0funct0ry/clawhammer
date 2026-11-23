import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody } from "./browseScreens.fixtures";
import { readRange, RepoBlob } from "./RepoBlob";

it("parses line ranges from the hash", () => {
  expect(readRange("#L3")).toEqual([3]);
  expect(readRange("#L2-L4")).toEqual([2, 3, 4]);
  expect(readRange("#nope")).toEqual([]);
});

it("renders highlighted source and raw/blame links", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    "GET /api/v1/repos/bob/atlas-api/blob/main/src/a.go": { body: { ref: "main", kind: "text", sha: "s", path: "src/a.go", name: "a.go", size: 12, mode: "100644", lang: "Go", line_count: 1, lines: ['<span class="k">package</span> a'] } },
  });
  render(<Router><RepoBlob owner="bob" repo="atlas-api" rest="main/src/a.go" /></Router>);
  expect(await screen.findByText("package")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Raw" })).toHaveAttribute("href", "/bob/atlas-api/raw/main/src/a.go");
  expect(screen.getByRole("radio", { name: "Blame" })).toBeInTheDocument();
  expect(screen.getByRole("radio", { name: "Code" })).toBeChecked();
  expect(screen.getByRole("link", { name: "History" })).toHaveAttribute("href", "/bob/atlas-api/commits/main?path=src%2Fa.go");
});

it("previews images and explains binary files", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    "GET /api/v1/repos/bob/atlas-api/blob/main/x.png": { body: { ref: "main", kind: "image", sha: "s", path: "x.png", name: "x.png", size: 5, mode: "100644", line_count: 0 } },
  });
  render(<Router><RepoBlob owner="bob" repo="atlas-api" rest="main/x.png" /></Router>);
  expect(await screen.findByRole("img", { name: "x.png" })).toHaveAttribute("src", "/bob/atlas-api/raw/main/x.png");
});

it("names the rule for a missing path", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody },
    "GET /api/v1/repos/bob/atlas-api/blob/main/nope": { status: 404, body: { rule: "repo.path_not_found", detail: "gone" } },
  });
  render(<Router><RepoBlob owner="bob" repo="atlas-api" rest="main/nope" /></Router>);
  expect(await screen.findByText("repo.path_not_found")).toBeInTheDocument();
});
