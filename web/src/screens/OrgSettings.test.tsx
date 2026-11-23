import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { OrgSettings } from "./OrgSettings";

const info = (can: boolean) => ({ org: { id: "o", slug: "acme", display_name: "Acme", description: "", member_create: true }, role: can ? "owner" : "member", can_manage: can, can_create_repo: true });

it("shows settings to owners", async () => {
  mockFetch({ "GET /api/v1/orgs/acme": { body: info(true) }, "GET /api/v1/orgs/acme/members": { body: { members: [] } }, "GET /api/v1/orgs/acme/teams": { body: { teams: [] } } });
  render(<Router><OrgSettings org="acme" /></Router>);
  expect(await screen.findByText("Members can create Repositories")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Rename" })).toBeDisabled();
});

it("hides settings from non-owners", async () => {
  mockFetch({ "GET /api/v1/orgs/acme": { body: info(false) } });
  render(<Router><OrgSettings org="acme" /></Router>);
  expect(await screen.findByText("Page not found")).toBeInTheDocument();
});
