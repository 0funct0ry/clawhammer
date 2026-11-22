import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { Register } from "./Register";
import { Router } from "../router/Router";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

const user = { id: "2", username: "bob", display_name: "bob", is_site_admin: false, created_at: "" };

it("registers with the invite token from the query string", async () => {
  window.history.pushState(null, "", "/register?invite=abc123");
  const calls = mockFetch({ "POST /api/v1/auth/register": { status: 201, body: { user, csrf: "c" } } });
  render(<Router><Register /></Router>);
  fireEvent.change(screen.getByLabelText("Username"), { target: { value: "bob" } });
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: "bob@x.io" } });
  fireEvent.change(screen.getByLabelText("Password"), { target: { value: "long enough pw" } });
  fireEvent.click(screen.getByRole("button", { name: "Create account" }));
  await waitFor(() => expect(sessionStore.get().user?.username).toBe("bob"));
  expect(JSON.parse(calls[0]!.init!.body as string)).toMatchObject({ username: "bob", invite: "abc123" });
});

it("shows a refused registration", async () => {
  window.history.pushState(null, "", "/register");
  mockFetch({ "POST /api/v1/auth/register": { status: 403, body: { rule: "registration.invite_invalid", detail: "this invite link is invalid, used or expired" } } });
  render(<Router><Register /></Router>);
  for (const [l, v] of [["Username", "bob"], ["Email", "b@x.io"], ["Password", "long enough pw"]]) fireEvent.change(screen.getByLabelText(l!), { target: { value: v } });
  fireEvent.click(screen.getByRole("button", { name: "Create account" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("invalid, used or expired");
});
