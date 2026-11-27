import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { OrgMembers } from "./OrgMembers";

const info = { org: { id: "o", slug: "acme", display_name: "Acme", description: "", member_create: true }, role: "owner", can_manage: true, can_create_repo: true };
const members = [{ id: "1", username: "sarah", display_name: "Sarah", role: "owner" }, { id: "2", username: "tom", display_name: "Tom", role: "member" }];

it("filters by search and role, and invites through the dialog", async () => {
  const calls = mockFetch({ "GET /api/v1/orgs/acme": { body: info }, "GET /api/v1/orgs/acme/members": { body: { members } }, "GET /api/v1/users": { body: { users: [] } }, "PUT /api/v1/orgs/acme/members/ann": { status: 204 } });
  render(<Router><OrgMembers org="acme" /></Router>);
  expect(await screen.findByText("tom")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("radio", { name: "Owners" }));
  expect(screen.queryByText("tom")).toBeNull();
  await userEvent.click(screen.getByRole("radio", { name: "All" }));
  await userEvent.type(screen.getByLabelText("Search members"), "tom");
  expect(screen.queryByText("sarah")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Invite" }));
  await userEvent.type(screen.getByLabelText("Username"), "ann");
  await userEvent.click(screen.getAllByRole("button", { name: "Invite" }).at(-1)!);
  expect(calls.some((c) => c.key === "PUT /api/v1/orgs/acme/members/ann")).toBe(true);
});
