import { render, screen, waitFor } from "@testing-library/react";
import { AuthGate } from "./AuthGate";
import { Router } from "../router/Router";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

const user = { id: "1", username: "bob", display_name: "Bob", is_site_admin: false, created_at: "" };
function at(path: string) {
  window.history.pushState(null, "", path);
  return render(<Router><AuthGate><div>app content</div></AuthGate></Router>);
}
beforeEach(() => sessionStore.set({ status: "loading" }));

it("redirects to /setup when setup is incomplete", async () => {
  mockFetch({ "GET /api/v1/setup/status": { body: { complete: false } } });
  at("/acme");
  await waitFor(() => expect(window.location.pathname).toBe("/setup"));
});

it("redirects signed-out visitors to /sign-in", async () => {
  mockFetch({ "GET /api/v1/setup/status": { body: { complete: true } }, "GET /api/v1/user": { status: 401, body: {} } });
  at("/acme");
  await waitFor(() => expect(window.location.pathname).toBe("/sign-in"));
});

it("renders the app for a signed-in user", async () => {
  mockFetch({ "GET /api/v1/setup/status": { body: { complete: true } }, "GET /api/v1/user": { body: { user, csrf: "c" } } });
  at("/acme");
  expect(await screen.findByText("app content")).toBeInTheDocument();
});
