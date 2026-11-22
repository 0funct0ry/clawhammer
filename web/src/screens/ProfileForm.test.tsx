import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { ProfileForm } from "./ProfileForm";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

const user = { id: "1", username: "bob", display_name: "Bob", email: "bob@x.io", is_site_admin: false, created_at: "" };

it("saves display name and email and updates the session", async () => {
  const calls = mockFetch({ "PATCH /api/v1/user": { body: { user: { ...user, display_name: "Bobby" } } } });
  render(<ProfileForm user={user} />);
  expect(screen.getByLabelText("Username")).toBeDisabled();
  fireEvent.change(screen.getByLabelText("Display name"), { target: { value: "Bobby" } });
  fireEvent.click(screen.getByRole("button", { name: "Save profile" }));
  await waitFor(() => expect(sessionStore.get().user?.display_name).toBe("Bobby"));
  expect(JSON.parse(calls[0]!.init!.body as string)).toEqual({ display_name: "Bobby", email: "bob@x.io" });
});

it("shows a conflicting email", async () => {
  mockFetch({ "PATCH /api/v1/user": { status: 409, body: { rule: "email.taken", detail: "that email is already registered" } } });
  render(<ProfileForm user={user} />);
  fireEvent.click(screen.getByRole("button", { name: "Save profile" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("already registered");
});
