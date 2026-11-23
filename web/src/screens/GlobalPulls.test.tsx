import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { page } from "./issues.fixtures";
import { pull } from "./pulls.fixtures";
import { GlobalPulls } from "./GlobalPulls";

it("lists Pull Requests across Repositories from /search/pulls", async () => {
  mockFetch({ "GET /api/v1/search/pulls": { body: page([pull(4, { title: "Add retry" })]) } });
  render(<Router><GlobalPulls /></Router>);
  expect(await screen.findByText("Add retry")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Created by you" })).toHaveAttribute("aria-current", "true");
});

it("shows an empty state naming the query", async () => {
  mockFetch({ "GET /api/v1/search/pulls": { body: page([]) } });
  render(<Router><GlobalPulls /></Router>);
  expect(await screen.findByText(/No Pull Requests match/)).toBeInTheDocument();
});
