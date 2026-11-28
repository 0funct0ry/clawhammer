import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import type { OrgInfo } from "../lib/orgs";
import { OrgHeader } from "./OrgHeader";

const info = (role: "owner" | "member" | "", manage: boolean): OrgInfo => ({ org: { id: "o", slug: "acme", display_name: "Acme", description: "", member_create: true, website: "", location: "", has_avatar: false, created_at: "" }, role, can_manage: manage, can_create_repo: true });

it("shows member and owner tabs by role and marks the active one", () => {
  render(<Router><OrgHeader info={info("owner", true)} tab="members" /></Router>);
  expect(screen.getByRole("tab", { name: "Members" })).toHaveAttribute("aria-selected", "true");
  expect(screen.getByRole("tab", { name: "Settings" })).toHaveAttribute("aria-selected", "false");
});

it("hides Members, Teams and Settings from outsiders", () => {
  render(<Router><OrgHeader info={info("", false)} tab="repositories" /></Router>);
  expect(screen.getByRole("tab", { name: "Repositories" })).toBeInTheDocument();
  expect(screen.queryByRole("tab", { name: "Members" })).toBeNull();
  expect(screen.queryByRole("tab", { name: "Teams" })).toBeNull();
  expect(screen.queryByRole("tab", { name: "Settings" })).toBeNull();
});

it("shows location, website and an uploaded avatar", () => {
  const info = { org: { id: "o1", slug: "northwind", display_name: "Northwind", description: "", member_create: true, website: "https://nw.dev", location: "Pune", has_avatar: true, created_at: "2026-01-01T00:00:00Z" }, role: "" as const, can_manage: false, can_create_repo: false };
  render(<OrgHeader info={info} tab="repositories" />);
  expect(screen.getByText("Pune")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "nw.dev" })).toHaveAttribute("href", "https://nw.dev");
  expect(screen.getByRole("img", { name: "Northwind" })).toHaveAttribute("src", "/api/v1/avatars/northwind");
});
