import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { setShowAgents } from "../lib/agentFeatures";
import { signInAs } from "../test-utils/session";
import { Rail } from "./Rail";

beforeEach(() => signInAs());

it("links to the global lists and marks the active one, with no counts or live dot", () => {
  setShowAgents(true);
  window.history.pushState(null, "", "/pulls");
  const { container } = render(<Router><Rail /></Router>);
  expect(screen.getByRole("link", { name: "Pull Requests" })).toHaveClass("on");
  expect(screen.getByRole("link", { name: "Pull Requests" })).toHaveAttribute("href", "/pulls");
  expect(screen.getByRole("link", { name: "Issues" })).toHaveAttribute("href", "/issues");
  expect(container.querySelector(".n, .live, h6")).toBeNull();
});

it("highlights nothing on a Repository page and hides Agents when agent features are off", () => {
  setShowAgents(false);
  window.history.pushState(null, "", "/acme/demo");
  const { container } = render(<Router><Rail /></Router>);
  expect(container.querySelector(".nav.on")).toBeNull();
  expect(screen.queryByRole("link", { name: "Agents" })).toBeNull();
  setShowAgents(true);
});
