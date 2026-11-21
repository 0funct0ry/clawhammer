import { render, screen } from "@testing-library/react";
import { setShowAgents } from "../lib/agentFeatures";
import { Who } from "./Who";

it("renders users and agents with a hover card", () => {
  setShowAgents(true);
  const { container } = render(<><Who k="tom" /><Who k="scout" /></>);
  expect(screen.getByText("Tom Reed")).toBeInTheDocument();
  expect(container.querySelector(".agentchip")).toHaveTextContent("scout");
  expect(screen.getByRole("tooltip")).toHaveTextContent("Daniel Brooks");
});

it("renders an agent as plain text when agent features are off", () => {
  setShowAgents(false);
  const { container } = render(<Who k="scout" />);
  expect(container.querySelector(".agentchip")).toBeNull();
  setShowAgents(true);
});
