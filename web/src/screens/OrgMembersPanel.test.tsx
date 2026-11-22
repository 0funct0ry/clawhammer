import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { OrgMembersPanel } from "./OrgMembersPanel";

const members = [{ id: "1", username: "sarah", display_name: "Sarah", role: "owner" }, { id: "2", username: "tom", display_name: "Tom", role: "member" }];

it("lists members and adds one", async () => {
  const calls = mockFetch({ "GET /api/v1/orgs/acme/members": { body: { members } }, "PUT /api/v1/orgs/acme/members/emily": { status: 204 } });
  render(<Router><OrgMembersPanel org="acme" /></Router>);
  expect(await screen.findByText("sarah")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Username"), "emily");
  await userEvent.click(screen.getByRole("button", { name: "Add member" }));
  await vi.waitFor(() => expect(calls.some((c) => c.key === "PUT /api/v1/orgs/acme/members/emily")).toBe(true));
});

it("explains why the last owner cannot be removed", async () => {
  mockFetch({ "GET /api/v1/orgs/acme/members": { body: { members } }, "DELETE /api/v1/orgs/acme/members/sarah": { status: 409, body: { rule: "org.last_owner", detail: "an Organization needs at least one owner" } } });
  render(<Router><OrgMembersPanel org="acme" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Remove sarah" }));
  expect(await screen.findByText(/at least one owner/)).toBeInTheDocument();
});

it("shows the server's message with the suggested action for an unknown user", async () => {
  mockFetch({
    "GET /api/v1/orgs/acme/members": { body: { members } },
    "PUT /api/v1/orgs/acme/members/toute": { status: 404, body: { rule: "user.not_found", detail: "No user named “toute” exists. Check the spelling, or ask a site admin to invite them to this instance first." } },
  });
  render(<Router><OrgMembersPanel org="acme" /></Router>);
  await userEvent.type(await screen.findByRole("combobox", { name: "Username" }), "toute");
  await userEvent.click(screen.getByRole("button", { name: "Add member" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(/Check the spelling, or ask a site admin to invite/);
});
