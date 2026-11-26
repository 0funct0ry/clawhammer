import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { Starred } from "./Starred";

const repo = { id: "1", owner: "acme", name: "demo", description: "d", visibility: "public", default_branch: "main", is_archived: false, empty: false, size_bytes: 0, pushed_at: null, created_at: "2026-01-01T00:00:00Z" };

it("lists starred Repositories", async () => {
  mockFetch({ "GET /api/v1/user/starred": { body: { repos: [repo] } } });
  render(<Router><Starred /></Router>);
  expect(await screen.findByRole("link", { name: "acme/demo" })).toBeInTheDocument();
});

it("shows an empty state", async () => {
  mockFetch({ "GET /api/v1/user/starred": { body: { repos: [] } } });
  render(<Router><Starred /></Router>);
  expect(await screen.findByText("No starred Repositories")).toBeInTheDocument();
});
