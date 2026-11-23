import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { TeamPage } from "./TeamPage";

const team = { id: "t", org_id: "o", slug: "backend", name: "backend", default_role: "write" };
const info = { org: { slug: "acme" }, role: "owner", can_manage: true };

it("lists members and lets owners add one", async () => {
  const calls = mockFetch({
    "GET /api/v1/orgs/acme": { body: info },
    "GET /api/v1/orgs/acme/teams/backend": { body: { team, members: [{ id: "1", username: "tom", display_name: "Tom" }] } },
    "PUT /api/v1/orgs/acme/teams/backend/members/emily": { status: 204 },
  });
  render(<Router><TeamPage org="acme" team="backend" /></Router>);
  expect(await screen.findByText("tom")).toBeInTheDocument();
  await userEvent.type(await screen.findByLabelText("Username"), "emily");
  await userEvent.click(screen.getByRole("button", { name: "Add to Team" }));
  await vi.waitFor(() => expect(calls.some((c) => c.key === "PUT /api/v1/orgs/acme/teams/backend/members/emily")).toBe(true));
});

it("shows 404 for a Team you cannot see", async () => {
  mockFetch({ "GET /api/v1/orgs/acme": { body: { ...info, can_manage: false } }, "GET /api/v1/orgs/acme/teams/backend": { status: 404, body: { rule: "org.not_found" } } });
  render(<Router><TeamPage org="acme" team="backend" /></Router>);
  expect(await screen.findByText("Page not found")).toBeInTheDocument();
});
