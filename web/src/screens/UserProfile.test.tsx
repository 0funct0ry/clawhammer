import { render, screen } from "@testing-library/react";
import { UserProfile } from "./UserProfile";
import { Router } from "../router/Router";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

beforeEach(() => sessionStore.set({ status: "authed", user: { id: "1", username: "bob", display_name: "Bob", is_site_admin: false, created_at: "" } }));

it("renders a real user's profile with an empty Repository list", async () => {
  mockFetch({ "GET /api/v1/repos": { body: { repos: [] } }, "GET /api/v1/users/bob": { body: { user: { id: "1", username: "bob", display_name: "Bob Stone", is_site_admin: false, created_at: "" } } } });
  render(<Router><UserProfile username="bob" /></Router>);
  expect(await screen.findByText("Bob Stone")).toBeInTheDocument();
  expect(screen.getByText("@bob")).toBeInTheDocument();
  expect(screen.getByText("No Repositories yet")).toBeInTheDocument();
});

it("shows 404 for an unknown user", async () => {
  mockFetch({});
  render(<Router><UserProfile username="nobody" /></Router>);
  expect(await screen.findByText("Page not found")).toBeInTheDocument();
});

it("lists the user's Repositories", async () => {
  mockFetch({
    "GET /api/v1/users/bob": { body: { user: { id: "1", username: "bob", display_name: "Bob Stone", is_site_admin: false, created_at: "" } } },
    "GET /api/v1/repos": { body: { repos: [{ id: "r1", owner: "bob", name: "atlas-api", description: "The API", visibility: "public", default_branch: "main", is_archived: false, empty: false, size_bytes: 1, pushed_at: "2026-01-01T00:00:00Z", created_at: "" }] } },
  });
  render(<Router><UserProfile username="bob" /></Router>);
  expect(await screen.findByText("atlas-api")).toBeInTheDocument();
  expect(screen.queryByText("No Repositories yet")).toBeNull();
});
