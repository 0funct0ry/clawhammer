import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { NewOrgDialog } from "./NewOrgDialog";

it("validates the name before enabling Create", async () => {
  render(<Router><NewOrgDialog open onClose={() => {}} /></Router>);
  const create = screen.getByRole("button", { name: "Create Organization" });
  expect(create).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Organization name"), "Bad Name!");
  expect(create).toBeDisabled();
  expect(screen.getByText(/Use lowercase letters/)).toBeInTheDocument();
  await userEvent.clear(screen.getByLabelText("Organization name"));
  await userEvent.type(screen.getByLabelText("Organization name"), "acme-co");
  expect(create).toBeEnabled();
});

it("creates the Organization with POST /orgs", async () => {
  const calls = mockFetch({ "POST /api/v1/orgs": { status: 201, body: { org: { slug: "acme-co" }, role: "owner" } } });
  const onClose = vi.fn();
  render(<Router><NewOrgDialog open onClose={onClose} /></Router>);
  await userEvent.type(screen.getByLabelText("Organization name"), "acme-co");
  await userEvent.click(screen.getByRole("button", { name: "Create Organization" }));
  await vi.waitFor(() => expect(onClose).toHaveBeenCalled());
  expect(calls.some((c) => c.key === "POST /api/v1/orgs")).toBe(true);
});

it("shows the server's refusal", async () => {
  mockFetch({ "POST /api/v1/orgs": { status: 409, body: { rule: "slug.taken", detail: "that name is already taken" } } });
  render(<Router><NewOrgDialog open onClose={() => {}} /></Router>);
  await userEvent.type(screen.getByLabelText("Organization name"), "taken");
  await userEvent.click(screen.getByRole("button", { name: "Create Organization" }));
  expect(await screen.findByText(/already taken/)).toBeInTheDocument();
});
