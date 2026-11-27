import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { OrgTeams } from "./OrgTeams";

const info = { org: { id: "o", slug: "acme", display_name: "Acme", description: "", member_create: true }, role: "owner", can_manage: true, can_create_repo: true };

it("lists Teams as cards and creates one from the dialog", async () => {
  const calls = mockFetch({ "GET /api/v1/orgs/acme": { body: info }, "GET /api/v1/orgs/acme/teams": { body: { teams: [{ id: "t", slug: "backend", name: "backend", default_role: "write" }] } }, "POST /api/v1/orgs/acme/teams": { status: 201 } });
  render(<Router><OrgTeams org="acme" /></Router>);
  expect(await screen.findByRole("link", { name: "backend" })).toHaveAttribute("href", "/acme/-/teams/backend");
  await userEvent.click(screen.getByRole("button", { name: "New Team" }));
  await userEvent.type(screen.getByLabelText("Team name"), "ops");
  await userEvent.click(screen.getByRole("button", { name: "Create Team" }));
  expect(calls.some((c) => c.key === "POST /api/v1/orgs/acme/teams")).toBe(true);
});
