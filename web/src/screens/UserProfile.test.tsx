import { render, screen } from "@testing-library/react";
import { UserProfile } from "./UserProfile";
import { Router } from "../router/Router";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

beforeEach(() => sessionStore.set({ status: "authed", user: { id: "1", username: "bob", display_name: "Bob", is_site_admin: false, created_at: "" } }));

it("renders a real user's profile with an empty Repository list", async () => {
  mockFetch({ "GET /api/v1/users/bob": { body: { user: { id: "1", username: "bob", display_name: "Bob Stone", is_site_admin: false, created_at: "" } } } });
  render(<Router><UserProfile username="bob" /></Router>);
  expect(await screen.findByText("Bob Stone")).toBeInTheDocument();
  expect(screen.getByText("@bob")).toBeInTheDocument();
  expect(screen.getByText("No Repositories yet")).toBeInTheDocument();
});

it("shows 404 for an unknown user", async () => {
  mockFetch({});
  render(<Router><UserProfile username="nobody" /></Router>);
  expect(await screen.findByText("404")).toBeInTheDocument();
});
