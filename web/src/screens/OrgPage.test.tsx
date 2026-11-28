import { render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import type { OrgInfo } from "../lib/orgs";
import { OrgPage } from "./OrgPage";

const info = (role: "owner" | "member" | "", manage: boolean): OrgInfo => ({ org: { id: "o", slug: "acme", display_name: "Acme Inc", description: "Tools", member_create: true, website: "", location: "", has_avatar: false, created_at: "" }, role, can_manage: manage, can_create_repo: true });

it("shows Repositories, Teams, members and the Settings link to owners", async () => {
  mockFetch({
    "GET /api/v1/repos": { body: { repos: [{ id: "r", owner: "acme", name: "atlas", description: "d", visibility: "internal", default_branch: "main", is_archived: false, empty: true, size_bytes: 0, pushed_at: null, created_at: "" }] } },
    "GET /api/v1/orgs/acme/members": { body: { members: [{ id: "1", username: "sarah", display_name: "Sarah" }] } },
    "GET /api/v1/orgs/acme/teams": { body: { teams: [{ id: "t", slug: "backend", name: "backend", default_role: "write" }] } },
  });
  render(<Router><OrgPage info={info("owner", true)} /></Router>);
  expect(await screen.findByText("atlas")).toBeInTheDocument();
  expect(await screen.findByText("backend")).toBeInTheDocument();
  expect(screen.getByRole("tab", { name: "Settings" })).toBeInTheDocument();
});

it("hides Teams and members from non-members", async () => {
  const calls = mockFetch({ "GET /api/v1/repos": { body: { repos: [] } } });
  render(<Router><OrgPage info={info("", false)} /></Router>);
  expect(await screen.findByText("No Repositories yet")).toBeInTheDocument();
  expect(screen.queryByText("Teams")).toBeNull();
  expect(calls.some((c) => c.key.includes("/members"))).toBe(false);
});
