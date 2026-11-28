import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { signInAs } from "../test-utils/session";
import { AvatarMenu } from "./AvatarMenu";

it("toggles the theme from the menu", async () => {
  signInAs();
  const t = vi.fn();
  render(<Router><AvatarMenu onTheme={t} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Account menu" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Toggle theme" }));
  expect(t).toHaveBeenCalled();
});

it("shows the account card, an icon on every item and the real shortcut hints", async () => {
  signInAs();
  render(<Router><AvatarMenu onTheme={() => {}} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Account menu" }));
  expect(screen.getByText(/^@daniel · site admin$/)).toBeInTheDocument();
  const items = screen.getAllByRole("menuitem");
  expect(items.map((i) => i.textContent)).toEqual(["Your profile", "Starred", "Transfer requests", "SettingsG S", "Site administration", "Toggle theme", "Keyboard shortcuts?", "Sign out"]);
  for (const i of items) expect(i.querySelector("svg")).not.toBeNull();
});

it("Starred opens the starred list", async () => {
  signInAs();
  render(<Router><AvatarMenu onTheme={() => {}} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Account menu" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Starred" }));
  expect(window.location.pathname).toBe("/-/starred");
});
