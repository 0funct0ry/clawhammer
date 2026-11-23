import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { RepoCode } from "./RepoCode";

const repo = { id: "1", owner: "bob", name: "atlas-api", description: "The API", visibility: "private", default_branch: "main", is_archived: false, empty: true, size_bytes: 0, pushed_at: null, created_at: "" };

it("shows quick setup for an empty real Repository", async () => {
  mockFetch({ "GET /api/v1/repos/bob/atlas-api": { body: { repo, clone: { http: "http://h/bob/atlas-api.git" } } } });
  render(<Router><RepoCode owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("Quick setup")).toBeInTheDocument();
  expect(screen.getByText("The API")).toBeInTheDocument();
  expect(screen.getByLabelText("HTTP clone URL")).toHaveValue("http://h/bob/atlas-api.git");
});

it("browses the tree and README once the Repository has a push", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: { repo: { ...repo, empty: false, pushed_at: "2026-01-01T00:00:00Z" }, clone: { http: "http://h/bob/atlas-api.git" } } },
    "GET /api/v1/repos/bob/atlas-api/tree/": { body: { ref: "main", kind: "branch", sha: "a".repeat(40), path: "", entries: [{ name: "main.go", type: "blob", mode: "100644", sha: "b", commit: { sha: "c", subject: "init", author: "Ann", when: "2026-01-01T00:00:00Z" } }], readme: { path: "README.md", html: "<h1>Hello</h1>" } } },
  });
  render(<Router><RepoCode owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("main.go")).toBeInTheDocument();
  expect(screen.getByRole("heading", { name: "Hello" })).toBeInTheDocument();
});

it("shows 404, not a mock page, for a missing Repository under any owner", async () => {
  mockFetch({});
  render(<Router><RepoCode owner="northwind" repo="atlas-api" /></Router>);
  expect(await screen.findByText("Page not found")).toBeInTheDocument();
  expect(screen.queryByText("README.md")).toBeNull();
});

it("shows 404 for an unknown user's Repository", async () => {
  mockFetch({});
  render(<Router><RepoCode owner="bob" repo="nope" /></Router>);
  expect(await screen.findByText("Page not found")).toBeInTheDocument();
});
