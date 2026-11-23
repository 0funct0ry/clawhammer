import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { ExploreUserRow } from "./ExploreUserRow";

it("shows name, handle and join year", () => {
  render(<Router><ul><ExploreUserRow user={{ username: "bob", display_name: "Bob Stone", created_at: "2025-03-01T00:00:00Z" }} /></ul></Router>);
  expect(screen.getByRole("link", { name: "Bob Stone" })).toHaveAttribute("href", "/bob");
  expect(screen.getByText("@bob · joined 2025")).toBeInTheDocument();
});
