import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminOrgs } from "./AdminOrgs";

it("lists Organizations and shows an empty state when there are none", async () => {
  mockFetch({ "GET /api/v1/admin/orgs": { body: { orgs: [{ slug: "acme", display_name: "Acme", members: 3, created_at: "2026-01-01T00:00:00Z" }] } } });
  const { unmount } = render(<Router><AdminOrgs /></Router>);
  expect(await screen.findByText("Acme")).toBeInTheDocument();
  unmount();
  mockFetch({ "GET /api/v1/admin/orgs": { body: { orgs: [] } } });
  render(<Router><AdminOrgs /></Router>);
  expect(await screen.findByText("No Organizations")).toBeInTheDocument();
});
