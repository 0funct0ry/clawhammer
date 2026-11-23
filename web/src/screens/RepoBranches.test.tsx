import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setSession } from "../lib/session";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody, sha } from "./browseScreens.fixtures";
import { RepoBranches } from "./RepoBranches";

const commit = { sha, subject: "tip", author: "Ann", when: new Date().toISOString() };
const old = { ...commit, when: "2020-01-01T00:00:00Z" };
const refs = { items: [
  { name: "main", kind: "branch", sha, default: true, protected: true, commit, ahead: 0, behind: 0 },
  { name: "feature", kind: "branch", sha, commit, ahead: 2, behind: 1 },
  { name: "ancient", kind: "branch", sha, commit: old, ahead: 1, behind: 40 }] };
const user = { id: "u", username: "bob", display_name: "Bob", is_site_admin: false, created_at: "" };

it("shows the default branch card, filters Active/Stale and searches", async () => {
  mockFetch({ "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/refs/branches": { body: refs } });
  render(<Router><RepoBranches owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText("protected")).toBeInTheDocument();
  expect(screen.getAllByRole("link", { name: "New Pull Request" })[0]).toHaveAttribute("href", expect.stringContaining("/compare/main...feature"));
  await userEvent.click(screen.getByRole("tab", { name: "Stale" }));
  expect(screen.queryByText("feature")).toBeNull();
  expect(screen.getByText("ancient")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("tab", { name: "Overview" }));
  await userEvent.type(screen.getByLabelText("Search branches"), "anc");
  expect(screen.queryByText("feature")).toBeNull();
});

it("shows the server's refusal when deleting a protected branch and keeps the dialog open", async () => {
  setSession({ user, csrf: "c" });
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/refs/branches": { body: refs },
    "GET /api/v1/repos/bob/atlas-api/branches/trash": { body: { branches: [] } },
    "DELETE /api/v1/repos/bob/atlas-api/branches/feature": { status: 403, body: { rule: "protection.deletion", detail: 'branch "feature" is protected and cannot be deleted.' } },
  });
  render(<Router><RepoBranches owner="bob" repo="atlas-api" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Actions for feature" }));
  await userEvent.click(screen.getByRole("menuitem", { name: /Delete/ }));
  await userEvent.click(screen.getByRole("button", { name: "Delete branch" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("is protected");
  expect(screen.getByRole("dialog")).toBeInTheDocument();
});

it("restores a deleted branch", async () => {
  setSession({ user, csrf: "c" });
  const calls = mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/refs/branches": { body: refs },
    "GET /api/v1/repos/bob/atlas-api/branches/trash": { body: { branches: [{ name: "gone", sha, deleted_by: "bob", deleted_at: new Date().toISOString() }] } },
    "POST /api/v1/repos/bob/atlas-api/branches/restore": { body: { name: "gone" } },
  });
  render(<Router><RepoBranches owner="bob" repo="atlas-api" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Restore" }));
  await waitFor(() => expect(calls.map((c) => c.key)).toContain("POST /api/v1/repos/bob/atlas-api/branches/restore"));
});

it("creates a branch from the dialog", async () => {
  setSession({ user, csrf: "c" });
  const calls = mockFetch({
    "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/refs/branches": { body: refs },
    "GET /api/v1/repos/bob/atlas-api/branches/trash": { body: { branches: [] } },
    "POST /api/v1/repos/bob/atlas-api/branches": { status: 201, body: { name: "x", sha } },
  });
  render(<Router><RepoBranches owner="bob" repo="atlas-api" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: /New branch/ }));
  await userEvent.type(screen.getByLabelText("Branch name"), "x");
  await userEvent.click(screen.getByRole("button", { name: "Create branch" }));
  await waitFor(() => expect(calls.map((c) => c.key)).toContain("POST /api/v1/repos/bob/atlas-api/branches"));
});

it("lists tags with archive downloads under Releases", async () => {
  mockFetch({ "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/refs/tags": { body: { items: [{ name: "v1.0", kind: "tag", sha, commit, ahead: 0, behind: 0 }] } } });
  render(<Router><RepoBranches owner="bob" repo="atlas-api" kind="tags" /></Router>);
  expect(await screen.findByRole("link", { name: "zip" })).toHaveAttribute("href", "/api/v1/repos/bob/atlas-api/archive/v1.0.zip");
  expect(screen.getByRole("link", { name: "tar.gz" })).toHaveAttribute("href", "/api/v1/repos/bob/atlas-api/archive/v1.0.tar.gz");
});

it("tells you how to create the first tag", async () => {
  mockFetch({ "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/refs/tags": { body: { items: [] } } });
  render(<Router><RepoBranches owner="bob" repo="atlas-api" kind="tags" /></Router>);
  expect(await screen.findByText(/No tags yet/)).toBeInTheDocument();
});
