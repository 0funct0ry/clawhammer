import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import type { OrgInfo } from "../lib/orgs";
import { OrgHeader } from "./OrgHeader";

const info = (role: "owner" | "member" | "", manage: boolean): OrgInfo => ({ org: { id: "o", slug: "acme", display_name: "Acme", description: "", member_create: true, created_at: "" }, role, can_manage: manage, can_create_repo: true });

it("shows member and owner tabs by role and marks the active one", () => {
  render(<Router><OrgHeader info={info("owner", true)} tab="members" /></Router>);
  expect(screen.getByRole("link", { name: "Members" })).toHaveAttribute("aria-current", "page");
  expect(screen.getByRole("link", { name: "Settings" })).toHaveAttribute("href", "/acme/-/settings/organization");
});

it("hides Members, Teams and Settings from outsiders", () => {
  render(<Router><OrgHeader info={info("", false)} tab="repositories" /></Router>);
  expect(screen.getByRole("link", { name: "Repositories" })).toBeInTheDocument();
  expect(screen.queryByRole("link", { name: "Members" })).toBeNull();
  expect(screen.queryByRole("link", { name: "Teams" })).toBeNull();
  expect(screen.queryByRole("link", { name: "Settings" })).toBeNull();
});
