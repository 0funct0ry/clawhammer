import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { ExploreRepoRow } from "./ExploreRepoRow";

it("links to the Repository and shows visibility and description", () => {
  render(<Router><ul><ExploreRepoRow repo={{ id: "1", owner: "acme", name: "demo", description: "A demo", visibility: "public", default_branch: "main", is_archived: false, empty: false, size_bytes: 0, pushed_at: null, created_at: "2026-01-01T00:00:00Z" }} /></ul></Router>);
  expect(screen.getByRole("link", { name: "acme/demo" })).toHaveAttribute("href", "/acme/demo");
  expect(screen.getByText("public")).toBeInTheDocument();
  expect(screen.getByText("A demo")).toBeInTheDocument();
});
