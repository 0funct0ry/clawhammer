import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { SettingsAppearance } from "./SettingsAppearance";

const user = { id: "1", username: "bob", display_name: "Bob", is_site_admin: false, created_at: "" };

it("saves the theme on the account and applies it", async () => {
  const calls = mockFetch({ "PUT /api/v1/user/preferences": { status: 204 } });
  render(<SettingsAppearance user={user} />);
  await userEvent.click(screen.getByRole("radio", { name: "Dark" }));
  expect(JSON.parse(String(calls[0]!.init!.body))).toEqual({ theme: "dark", tab_size: 4, diff_view: "unified" });
  expect(document.documentElement.getAttribute("data-theme")).toBe("dark");
  await userEvent.click(screen.getByRole("radio", { name: "Split" }));
  expect(JSON.parse(String(calls[1]!.init!.body))).toEqual({ theme: "dark", tab_size: 4, diff_view: "split" });
  document.documentElement.removeAttribute("data-theme");
});
