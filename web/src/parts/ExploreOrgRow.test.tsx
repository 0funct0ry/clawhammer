import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { ExploreOrgRow } from "./ExploreOrgRow";

it("shows counts and links to the Organization", () => {
  render(<Router><ul><ExploreOrgRow org={{ slug: "acme", display_name: "Acme Inc", description: "Tools", repo_count: 5, member_count: 7 }} /></ul></Router>);
  expect(screen.getByRole("link", { name: "Acme Inc" })).toHaveAttribute("href", "/acme");
  expect(screen.getByText("@acme · 5 repositories · 7 members")).toBeInTheDocument();
});
