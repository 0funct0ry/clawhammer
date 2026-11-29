import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody } from "./browseScreens.fixtures";
import { RunList } from "./RunList";

it("keeps the empty state and adds the Pipelines sidebar inside a Repository", async () => {
  mockFetch({ "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/pipelines": { body: { pipelines: [] } } });
  render(<Router><RunList owner="bob" repo="atlas-api" /></Router>);
  expect(screen.getByText("No Runs yet")).toBeInTheDocument();
  expect(await screen.findByRole("navigation", { name: "Pipelines" })).toBeInTheDocument();
});

it("is a plain empty state on the global /runs page", () => {
  render(<Router><RunList /></Router>);
  expect(screen.getByText("No Runs yet")).toBeInTheDocument();
  expect(screen.queryByRole("navigation", { name: "Pipelines" })).toBeNull();
});
