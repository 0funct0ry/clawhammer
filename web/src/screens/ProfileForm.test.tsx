import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { ProfileForm } from "./ProfileForm";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

const user = { id: "1", username: "bob", display_name: "Bob", email: "bob@x.io", is_site_admin: false, created_at: "" };

it("saves the public profile and updates the session", async () => {
  const calls = mockFetch({ "PATCH /api/v1/user/profile": { body: { user: { ...user, display_name: "Bobby" } } } });
  render(<ProfileForm user={user} />);
  fireEvent.change(screen.getByLabelText("Display name"), { target: { value: "Bobby" } });
  fireEvent.change(screen.getByLabelText("Location"), { target: { value: "Pune" } });
  fireEvent.click(screen.getByRole("button", { name: "Save profile" }));
  await waitFor(() => expect(sessionStore.get().user?.display_name).toBe("Bobby"));
  expect(JSON.parse(calls[0]!.init!.body as string)).toEqual({ display_name: "Bobby", website: "", location: "Pune", bio: "" });
});

it("shows a server error", async () => {
  mockFetch({ "PATCH /api/v1/user/profile": { status: 422, body: { rule: "profile.website", detail: "the website must start with http:// or https://" } } });
  render(<ProfileForm user={user} />);
  fireEvent.click(screen.getByRole("button", { name: "Save profile" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("http://");
});
