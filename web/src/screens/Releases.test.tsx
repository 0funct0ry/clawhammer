import { render, screen } from "@testing-library/react";
import { release } from "../lib/releases.fixtures";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { repoBody } from "./browseScreens.fixtures";
import { Releases } from "./Releases";

const base = { "GET /api/v1/repos/bob/atlas-api": { body: repoBody }, "POST /api/v1/markdown": { body: { html: "<p>Hello</p>" } } };

it("lists Releases with the Tags switch and RSS link", async () => {
  mockFetch({ ...base, "GET /api/v1/repos/bob/atlas-api/releases": { body: { items: [release], next_cursor: "" } } });
  render(<Router><Releases owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByRole("link", { name: "v1.0.0" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Tags" })).toHaveAttribute("href", "/bob/atlas-api/tags");
  expect(screen.getByRole("link", { name: /RSS/ })).toHaveAttribute("href", "/bob/atlas-api/releases.atom");
  expect(screen.queryByRole("button", { name: "Load more" })).toBeNull();
});

it("shows the empty state", async () => {
  mockFetch({ ...base, "GET /api/v1/repos/bob/atlas-api/releases": { body: { items: [], next_cursor: "" } } });
  render(<Router><Releases owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByText(/No Releases yet/)).toBeInTheDocument();
});

it("offers Load more when there is a next page", async () => {
  mockFetch({ ...base, "GET /api/v1/repos/bob/atlas-api/releases": { body: { items: [release], next_cursor: "1" } } });
  render(<Router><Releases owner="bob" repo="atlas-api" /></Router>);
  expect(await screen.findByRole("button", { name: "Load more" })).toBeInTheDocument();
});
