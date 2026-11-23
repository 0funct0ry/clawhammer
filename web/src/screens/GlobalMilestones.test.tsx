import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { GlobalMilestones } from "./GlobalMilestones";

it("lists Milestones across Repositories with progress and counts", async () => {
  mockFetch({ "GET /api/v1/search/milestones": { body: { milestones: [{ id: "M1", title: "v1.0", description: "First", due_on: "2026-12-01T00:00:00Z", state: "open", open_issues: 1, closed_issues: 3, owner: "acme", repo: "demo" }], open_count: 1, closed_count: 4, next_cursor: "" } } });
  render(<Router><GlobalMilestones /></Router>);
  expect(await screen.findByText("v1.0")).toBeInTheDocument();
  expect(screen.getByText("acme/demo")).toBeInTheDocument();
  expect(screen.getByText(/75% complete · 1 open · 3 closed/)).toBeInTheDocument();
  expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "75");
  expect(screen.getByRole("button", { name: "4 Closed" })).toBeInTheDocument();
});

it("shows an empty state", async () => {
  mockFetch({ "GET /api/v1/search/milestones": { body: { milestones: [], open_count: 0, closed_count: 0, next_cursor: "" } } });
  render(<Router><GlobalMilestones /></Router>);
  expect(await screen.findByText("No open Milestones")).toBeInTheDocument();
});
