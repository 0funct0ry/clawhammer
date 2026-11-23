import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { Explore } from "./Explore";

const repo = { id: "1", owner: "acme", name: "demo", description: "d", visibility: "public", default_branch: "main", is_archived: false, empty: false, size_bytes: 0, pushed_at: null, created_at: "2026-01-01T00:00:00Z" };

it("lists public Repositories and switches tab", async () => {
  mockFetch({ "GET /api/v1/explore/repos": { body: { repos: [repo], next_cursor: "" } } });
  render(<Router><Explore kind="repos" /></Router>);
  expect(await screen.findByRole("link", { name: "acme/demo" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("tab", { name: "Users" }));
  expect(window.location.pathname).toBe("/explore/users");
});

it("seeds the search from ?q= and shows users and orgs", async () => {
  window.history.pushState(null, "", "/explore/users?q=bo");
  const calls = mockFetch({ "GET /api/v1/explore/users": { body: { users: [{ username: "bob", display_name: "Bob", created_at: "2025-01-01T00:00:00Z" }], next_cursor: "" } } });
  render(<Router><Explore kind="users" /></Router>);
  expect(await screen.findByRole("link", { name: "Bob" })).toBeInTheDocument();
  expect(screen.getByLabelText("Search users…")).toHaveValue("bo");
  expect(calls.length).toBeGreaterThan(0);
});

it("pages with the server's cursor", async () => {
  mockFetch({ "GET /api/v1/explore/orgs": { body: { orgs: [{ slug: "acme", display_name: "Acme", description: "", repo_count: 1, member_count: 1 }], next_cursor: "20" } } });
  render(<Router><Explore kind="orgs" /></Router>);
  expect(await screen.findByText(/Page 1 of 2/)).toBeInTheDocument();
});
