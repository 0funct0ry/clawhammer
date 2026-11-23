import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { OwnerPage } from "./OwnerPage";

beforeEach(() => signInAs());

it("renders an Organization page for an org slug", async () => {
  mockFetch({
    "GET /api/v1/owners/acme": { body: { kind: "org", org: { id: "o", slug: "acme", display_name: "Acme Inc", description: "", member_create: true, created_at: "" }, role: "", can_manage: false, can_create_repo: false } },
    "GET /api/v1/repos": { body: { repos: [] } },
  });
  render(<Router><OwnerPage owner="acme" /></Router>);
  expect(await screen.findByText("Acme Inc")).toBeInTheDocument();
});

it("shows 404 for an unknown slug", async () => {
  mockFetch({ "GET /api/v1/owners/nope": { status: 404, body: { rule: "org.not_found" } } });
  render(<Router><OwnerPage owner="nope" /></Router>);
  expect(await screen.findByText("Page not found")).toBeInTheDocument();
});
