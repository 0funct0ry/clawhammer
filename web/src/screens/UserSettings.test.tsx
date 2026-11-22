import { render, screen } from "@testing-library/react";
import { UserSettings } from "./UserSettings";
import { Router } from "../router/Router";
import { sessionStore } from "../lib/session";

beforeEach(() => sessionStore.set({ status: "authed", user: { id: "1", username: "bob", display_name: "Bob", email: "b@x.io", is_site_admin: false, created_at: "" } }));

it("shows the profile form by default and the password form on its tab", () => {
  const { unmount } = render(<Router><UserSettings /></Router>);
  expect(screen.getByLabelText("Display name")).toHaveValue("Bob");
  unmount();
  render(<Router><UserSettings section="password" /></Router>);
  expect(screen.getByLabelText("Current password")).toBeInTheDocument();
});
