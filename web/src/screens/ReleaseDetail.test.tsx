import { render, screen } from "@testing-library/react";
import { release } from "../lib/releases.fixtures";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody } from "./browseScreens.fixtures";
import { ReleaseDetail } from "./ReleaseDetail";

const base = { "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "POST /api/v1/markdown": { body: { html: "<p>Hello</p>" } } };

it("shows the Release with assets and a moved-tag warning", async () => {
  mockFetch({ ...base, "GET /api/v1/repos/bob/atlas-api/releases/v1.0.0": { body: { ...release, tag_moved: true } } });
  render(<Router><ReleaseDetail owner="bob" repo="atlas-api" tag="v1.0.0" /></Router>);
  expect(await screen.findByRole("heading", { name: "One" })).toBeInTheDocument();
  expect(screen.getByRole("list", { name: "Assets" })).toBeInTheDocument();
  expect(screen.getByText(/different commit/)).toBeInTheDocument();
});

it("shows the not-found page for a missing or hidden Release", async () => {
  mockFetch({ ...base });
  render(<Router><ReleaseDetail owner="bob" repo="atlas-api" tag="nope" /></Router>);
  expect(await screen.findByText(/not found/i)).toBeInTheDocument();
});
