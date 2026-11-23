import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { page } from "../screens/issues.fixtures";
import { pull } from "../screens/pulls.fixtures";
import { mockFetch } from "../test-utils/mockFetch";
import { MyPulls } from "./MyPulls";

it("lists your open Pull Requests across Repositories", async () => {
  mockFetch({ "GET /api/v1/search/issues": { body: page([pull(3, { title: "Add retry" })]) } });
  render(<Router><MyPulls /></Router>);
  expect(await screen.findByText("Add retry")).toBeInTheDocument();
  expect(screen.getByText(/bob\/atlas-api/)).toBeInTheDocument();
});

it("shows an empty state", async () => {
  mockFetch({ "GET /api/v1/search/issues": { body: page([]) } });
  render(<Router><MyPulls /></Router>);
  expect(await screen.findByText("You have no open Pull Requests.")).toBeInTheDocument();
});
