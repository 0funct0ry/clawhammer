import { render, screen } from "@testing-library/react";
import { release } from "../../lib/releases.fixtures";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { ReleasesWidget } from "./ReleasesWidget";

it("shows the Latest Release with the count", async () => {
  mockFetch({ "GET /api/v1/repos/bob/atlas-api/releases/latest": { body: release } });
  render(<Router><ReleasesWidget owner="bob" repo="atlas-api" count={4} /></Router>);
  expect(await screen.findByRole("link", { name: "v1.0.0" })).toBeInTheDocument();
  expect(screen.getByText("Latest")).toBeInTheDocument();
  expect(screen.getByText("4")).toBeInTheDocument();
});

it("says so when nothing is published", async () => {
  mockFetch({});
  render(<Router><ReleasesWidget owner="bob" repo="atlas-api" count={0} /></Router>);
  expect(await screen.findByText("No releases published")).toBeInTheDocument();
});
