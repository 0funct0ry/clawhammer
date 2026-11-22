import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { SignIn } from "./SignIn";
import { Router } from "../router/Router";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

const user = { id: "1", username: "bob", display_name: "Bob", is_site_admin: false, created_at: "" };
const submit = () => {
  fireEvent.change(screen.getByLabelText("Username or email"), { target: { value: "bob" } });
  fireEvent.change(screen.getByLabelText("Password"), { target: { value: "pw" } });
  fireEvent.click(screen.getByRole("button", { name: "Sign in" }));
};

it("signs in with valid credentials", async () => {
  sessionStore.set({ status: "anon" });
  mockFetch({ "POST /api/v1/auth/sign-in": { body: { user, csrf: "c" } } });
  render(<Router><SignIn /></Router>);
  submit();
  await waitFor(() => expect(sessionStore.get().status).toBe("authed"));
});

it("shows invalid credentials and the lockout message", async () => {
  sessionStore.set({ status: "anon" });
  mockFetch({ "POST /api/v1/auth/sign-in": { status: 401, body: { rule: "auth.invalid_credentials", detail: "invalid username or password" } } });
  render(<Router><SignIn /></Router>);
  submit();
  expect(await screen.findByRole("alert")).toHaveTextContent("invalid username or password");
  mockFetch({ "POST /api/v1/auth/sign-in": { status: 429, body: { rule: "auth.locked", detail: "too many failed attempts; try again in 30 seconds" }, headers: { "Retry-After": "30" } } });
  fireEvent.click(screen.getByRole("button", { name: "Sign in" }));
  await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent("try again in 30 seconds"));
});

it("links to registration only when it is open", () => {
  sessionStore.set({ status: "anon", registration: "open" });
  const { unmount } = render(<Router><SignIn /></Router>);
  expect(screen.getByText("Create an account")).toBeInTheDocument();
  unmount();
  sessionStore.set({ status: "anon", registration: "invite" });
  render(<Router><SignIn /></Router>);
  expect(screen.queryByText("Create an account")).toBeNull();
});
