import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { SettingsAccount } from "./SettingsAccount";

const user = { id: "1", username: "bob", display_name: "Bob", is_site_admin: false, created_at: "" };

it("deletes the account only with a password and the typed username", async () => {
  const calls = mockFetch({ "GET /api/v1/user/emails": { body: { emails: [] } }, "DELETE /api/v1/user": { status: 204 }, "POST /api/v1/auth/sign-out": { status: 204 } });
  render(<Router><SettingsAccount user={user} /></Router>);
  expect(screen.getByRole("button", { name: "Delete account" })).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Your password"), "pw");
  await userEvent.click(screen.getByRole("button", { name: "Delete account" }));
  const ok = screen.getAllByRole("button", { name: "Delete account" }).at(-1)!;
  expect(ok).toBeDisabled();
  await userEvent.type(screen.getByRole("textbox", { name: /Type/ }), "bob");
  await userEvent.click(ok);
  expect(calls.some((c) => c.key === "DELETE /api/v1/user")).toBe(true);
});
