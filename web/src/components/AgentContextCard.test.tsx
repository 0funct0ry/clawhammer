import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { AgentContextCard } from "./AgentContextCard";

it("shows the preview and links to the file", () => {
  render(<Router><AgentContextCard base="/o/r" refName="main" card={{ path: "AGENTS.md", preview: "## Build\nmake test", lines: 2 }} /></Router>);
  expect(screen.getByText(/make test/)).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Open AGENTS.md" })).toHaveAttribute("href", "/o/r/blob/main/AGENTS.md");
});
