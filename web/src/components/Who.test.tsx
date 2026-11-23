import { render, screen } from "@testing-library/react";
import { setShowAgents } from "../lib/agentFeatures";
import { Who } from "./Who";

it("renders a user with their display name and an agent as a chip", () => {
  setShowAgents(true);
  const { container } = render(<><Who k="tom" name="Tom Reed" /><Who k="scout" agent /></>);
  expect(screen.getByText("Tom Reed")).toBeInTheDocument();
  expect(container.querySelector(".agentchip")).toHaveTextContent("scout");
});

it("falls back to the handle when no name is known", () => {
  render(<Who k="bob" />);
  expect(screen.getByText("bob")).toBeInTheDocument();
});

it("renders an agent as plain text when agent features are off", () => {
  setShowAgents(false);
  const { container } = render(<Who k="scout" agent />);
  expect(container.querySelector(".agentchip")).toBeNull();
  setShowAgents(true);
});
