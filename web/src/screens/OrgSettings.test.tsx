import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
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

it("deletes the Organization only after typing its name", async () => {
  const calls = mockFetch({ "GET /api/v1/orgs/acme": { body: info(true) }, "DELETE /api/v1/orgs/acme": { status: 204 } });
  render(<Router><OrgSettings org="acme" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Delete" }));
  const ok = screen.getAllByRole("button", { name: "Delete" }).at(-1)!;
  expect(ok).toBeDisabled();
  await userEvent.type(screen.getByRole("textbox", { name: /Type/ }), "acme");
  await userEvent.click(ok);
  expect(calls.some((c) => c.key === "DELETE /api/v1/orgs/acme")).toBe(true);
});

it("lists and adds Organization labels", async () => {
  const calls = mockFetch({ "GET /api/v1/orgs/acme": { body: info(true) }, "GET /api/v1/orgs/acme/labels": { body: { labels: [{ id: "l", name: "bug", color: "d73a4a", description: "" }] } }, "POST /api/v1/orgs/acme/labels": { status: 201 } });
  render(<Router><OrgSettings org="acme" section="labels" /></Router>);
  expect(await screen.findByText("bug")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Label name"), "docs");
  await userEvent.click(screen.getByRole("button", { name: "Add label" }));
  expect(calls.some((c) => c.key === "POST /api/v1/orgs/acme/labels")).toBe(true);
});
