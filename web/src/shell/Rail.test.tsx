import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { setShowAgents } from "../lib/agentFeatures";
import { Rail } from "./Rail";

it("marks the active entry and shows the live dot", () => {
  setShowAgents(true);
  window.history.pushState(null, "", "/northwind/atlas-api/runs/318");
  const { container } = render(<Router><Rail /></Router>);
  expect(screen.getByRole("link", { name: /Runs/ })).toHaveClass("on");
  expect(container.querySelector(".live")).not.toBeNull();
});
