import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { NewOrg } from "./NewOrg";

it("validates the slug and creates the Organization", async () => {
  signInAs();
  mockFetch({ "POST /api/v1/orgs": { status: 201, body: { org: { slug: "acme" } } }, "GET /api/v1/orgs": { body: { orgs: [] } } });
  render(<Router><NewOrg /></Router>);
  const slug = screen.getByLabelText("Organization name");
  await userEvent.type(slug, "Bad Name");
  expect(screen.getByRole("button", { name: "Create Organization" })).toBeDisabled();
  await userEvent.clear(slug);
  await userEvent.type(slug, "acme");
  await userEvent.click(screen.getByRole("button", { name: "Create Organization" }));
  await waitFor(() => expect(window.location.pathname).toBe("/acme"));
});
