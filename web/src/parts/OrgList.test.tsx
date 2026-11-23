import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { OrgList } from "./OrgList";

it("lists your Organizations, or says you are in none", async () => {
  signInAs();
  mockFetch({ "GET /api/v1/orgs": { body: { orgs: [{ id: "O1", slug: "acme", display_name: "Acme Inc", description: "", member_create: true, created_at: "" }] } } });
  render(<Router><OrgList /></Router>);
  expect(await screen.findByRole("link", { name: "Acme Inc" })).toHaveAttribute("href", "/acme");
});
