import { render, screen } from "@testing-library/react";
import { release } from "../lib/releases.fixtures";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody } from "./browseScreens.fixtures";
import { NewRelease } from "./NewRelease";

const refs = { "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "GET /api/v1/repos/bob/atlas-api/refs/branches": { body: { items: [{ name: "main", kind: "branch", sha: "a", ahead: 0, behind: 0 }] } }, "GET /api/v1/repos/bob/atlas-api/refs/tags": { body: { items: [] } } };

it("renders the empty form for a new Release", async () => {
  mockFetch(refs);
  render(<Router><NewRelease owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByLabelText("Tag")).toBeInTheDocument();
  expect(screen.getByRole("heading", { name: "New release" })).toBeInTheDocument();
});

it("loads the Release for editing", async () => {
  mockFetch({ ...refs, "GET /api/v1/repos/bob/atlas-api/releases/v1.0.0": { body: release } });
  render(<Router><NewRelease owner="bob" repo="atlas-api" tag="v1.0.0" /></Router>);
  expect(await screen.findByDisplayValue("One")).toBeInTheDocument();
  expect(screen.getByRole("heading", { name: "Edit v1.0.0" })).toBeInTheDocument();
});
