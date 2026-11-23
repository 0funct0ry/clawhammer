import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { issue, page } from "./issues.fixtures";
import { GlobalIssues } from "./GlobalIssues";

it("lists Issues across Repositories with their repo name", async () => {
  mockFetch({ "GET /api/v1/search/issues": { body: page([issue(4, { title: "Cross repo" })]) } });
  render(<Router><GlobalIssues /></Router>);
  expect(await screen.findByText("Cross repo")).toBeInTheDocument();
  expect(screen.getByText(/bob\/atlas-api #4/)).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Assigned to you" })).toHaveAttribute("aria-current", "true");
});
