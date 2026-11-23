import { render, screen } from "@testing-library/react";
import { setShowAgents } from "../lib/agentFeatures";
import { Router } from "../router/Router";
import { NavLinks } from "./NavLinks";

it("marks the current section and hides Agents when off", () => {
  setShowAgents(false);
  window.history.pushState(null, "", "/milestones");
  render(<Router><NavLinks /></Router>);
  expect(screen.getByRole("link", { name: "Milestones" })).toHaveAttribute("aria-current", "page");
  expect(screen.queryByRole("link", { name: "Agents" })).toBeNull();
});
