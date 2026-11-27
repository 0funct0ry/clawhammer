import { render, screen } from "@testing-library/react";
import { UserSettings } from "./UserSettings";
import { Router } from "../router/Router";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

beforeEach(() => sessionStore.set({ status: "authed", user: { id: "1", username: "bob", display_name: "Bob", email: "b@x.io", is_site_admin: false, created_at: "" } }));

it("shows the profile form by default and the password form under Password and 2FA", async () => {
  mockFetch({ "GET /api/v1/user/sessions": { body: { sessions: [], current: "" } } });
  const { unmount } = render(<Router><UserSettings /></Router>);
  expect(screen.getByLabelText("Display name")).toHaveValue("Bob");
  expect(screen.getByRole("link", { name: "Access tokens" })).toBeInTheDocument();
  unmount();
  render(<Router><UserSettings section="security" /></Router>);
  expect(screen.getByLabelText("Current password")).toBeInTheDocument();
  expect(await screen.findByText("No active sessions")).toBeInTheDocument();
});

it("404s unknown sections", async () => {
  render(<Router><UserSettings section="nope" /></Router>);
  expect(await screen.findByText("Page not found")).toBeInTheDocument();
});

it("shows the Personal Access Tokens panel on its tab", async () => {
  mockFetch({ "GET /api/v1/user/tokens": { body: { tokens: [] } } });
  render(<Router><UserSettings section="tokens" /></Router>);
  expect(await screen.findByText("No tokens yet")).toBeInTheDocument();
});
