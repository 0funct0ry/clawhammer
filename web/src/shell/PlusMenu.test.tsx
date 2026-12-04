import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setShowAgents } from "../lib/agentFeatures";
import { Router } from "../router/Router";
import { PlusMenu } from "./PlusMenu";

it("offers New Migration, and adds New Agent when agent features are on", async () => {
  setShowAgents(true);
  window.history.pushState(null, "", "/");
  render(<Router><PlusMenu /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Create" }));
  expect(screen.getByRole("menuitem", { name: "New Agent" })).toBeInTheDocument();
  expect(screen.getByRole("menuitem", { name: "New Migration" })).toBeInTheDocument();
});
