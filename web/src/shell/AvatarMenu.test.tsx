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
