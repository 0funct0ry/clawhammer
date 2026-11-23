import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { pull } from "../screens/pulls.fixtures";
import { PullRow } from "./PullRow";

it("links to the Pull Request and shows branches", () => {
  render(<Router><PullRow issue={pull(7, { title: "Add retry" })} /></Router>);
  expect(screen.getByRole("link")).toHaveAttribute("href", "/bob/atlas-api/pulls/7");
  expect(screen.getByText("Add retry")).toBeInTheDocument();
  expect(screen.getByText("feat")).toBeInTheDocument();
  expect(screen.getByText("main")).toBeInTheDocument();
});

it("shows merged pull requests as merged and prefixes the Repository when asked", () => {
  render(<Router><PullRow showRepo issue={pull(7, { state: "closed" }, { merged_at: "2026-01-02T00:00:00Z" })} /></Router>);
  expect(screen.getByText(/bob\/atlas-api/)).toBeInTheDocument();
  expect(screen.getByText(/merged/)).toBeInTheDocument();
});
