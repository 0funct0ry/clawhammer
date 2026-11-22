import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { issue, page } from "../screens/issues.fixtures";
import { mockFetch } from "../test-utils/mockFetch";
import { AssignedIssues } from "./AssignedIssues";

it("shows assigned Issues", async () => {
  mockFetch({ "GET /api/v1/search/issues": { body: page([issue(9, { title: "Mine" })]) } });
  render(<Router><AssignedIssues /></Router>);
  expect(await screen.findByText("Mine")).toBeInTheDocument();
});

it("shows an empty state", async () => {
  mockFetch({ "GET /api/v1/search/issues": { body: page([]) } });
  render(<Router><AssignedIssues /></Router>);
  expect(await screen.findByText("Nothing is assigned to you.")).toBeInTheDocument();
});
