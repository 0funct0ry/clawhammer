import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setShowAgents } from "../lib/agentFeatures";
import { signInAs } from "../test-utils/session";
import { mockFetch } from "../test-utils/mockFetch";
import { Router } from "../router/Router";
import { Leases } from "./Leases";

const lease = { id: "L1", repo_id: "r", holder_id: "h", holder: "scout", target_kind: "issue", target: "42", purpose: "fix retry", acquired_at: "", expires_at: "2099-01-01T00:00:00Z", renew_count: 0 };
vi.mock("../parts/RepoHead", () => ({ RepoHead: ({ tab }: { tab: string }) => <nav aria-label="Repository">{tab}</nav> }));
const repoRoutes = {};

beforeEach(() => { setShowAgents(true); signInAs(); });
afterEach(() => setShowAgents(false));

it("lists active Leases and asks before breaking one", async () => {
  mockFetch({ ...repoRoutes, "GET /api/v1/repos/o/r/leases": { body: [lease] } });
  render(<Router><Leases owner="o" repo="r" /></Router>);
  expect(await screen.findByText("fix retry")).toBeInTheDocument();
  expect(screen.getByText(/leased by @scout/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Break" }));
  expect(screen.getByRole("dialog", { name: "Break Lease" })).toBeInTheDocument();
});

it("shows an empty state when nothing is held", async () => {
  mockFetch({ ...repoRoutes, "GET /api/v1/repos/o/r/leases": { body: [] } });
  render(<Router><Leases owner="o" repo="r" /></Router>);
  expect(await screen.findByText("No Leases held")).toBeInTheDocument();
});

it("is absent with agent features off", () => {
  setShowAgents(false);
  mockFetch({});
  render(<Router><Leases owner="o" repo="r" /></Router>);
  expect(screen.queryByText("No Leases held")).toBeNull();
});
