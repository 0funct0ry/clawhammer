import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { NotFound } from "./NotFound";

it("explains the 404 and goes back to the dashboard", async () => {
  window.history.pushState(null, "", "/nope");
  render(<Router><NotFound /></Router>);
  expect(screen.getByText("Page not found")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Back to dashboard" }));
  expect(window.location.pathname).toBe("/");
});
