import { render, screen } from "@testing-library/react";
import { ApiError } from "../lib/api";
import { Router } from "../router/Router";
import { BrowseError } from "./BrowseError";

it("names the rule and offers a way back for a missing ref", () => {
  render(<Router><BrowseError error={new ApiError(404, "repo.ref_not_found", "no such ref")} home="/o/r" /></Router>);
  expect(screen.getByText("repo.ref_not_found")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: /default branch/ })).toHaveAttribute("href", "/o/r");
});

it("shows a generic title for other errors", () => {
  render(<Router><BrowseError error={new ApiError(500, "internal", "boom")} home="/o/r" /></Router>);
  expect(screen.getByText("Could not load")).toBeInTheDocument();
});
