import { render, screen } from "@testing-library/react";
import { setShowAgents } from "../lib/agentFeatures";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { page } from "./issues.fixtures";
import { Home } from "./Home";

beforeEach(() => { signInAs(); setShowAgents(false); });

it("shows the greeting, real KPI numbers, the feed and the right column", async () => {
  mockFetch({
    "GET /api/v1/search/pulls": { body: page([], { open_count: 2 }) },
    "GET /api/v1/search/issues": { body: page([], { open_count: 5 }) },
    "GET /api/v1/feed": { body: { items: [], next_cursor: "" } },
    "GET /api/v1/repos": { body: { repos: [] } },
    "GET /api/v1/orgs": { body: { orgs: [] } },
  });
  render(<Router><Home /></Router>);
  expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(/Daniel/);
  expect(await screen.findByText("5")).toBeInTheDocument();
  expect(screen.getByText("2")).toBeInTheDocument();
  expect(await screen.findByText("No activity yet")).toBeInTheDocument();
  expect(screen.getByText("Repositories")).toBeInTheDocument();
  expect(screen.getByText("Organizations")).toBeInTheDocument();
  expect(screen.queryByText("Active Agents")).toBeNull();
});

it("shows agent cards only when agent features are on", async () => {
  setShowAgents(true);
  mockFetch({ "GET /api/v1/user/agents": { body: { agents: [{ id: "1", slug: "scout", owner: "daniel", sponsor: "daniel", paused: false }], enabled: true } } });
  render(<Router><Home /></Router>);
  expect(await screen.findByText("Active Agents")).toBeInTheDocument();
  expect(await screen.findByText("active · @daniel")).toBeInTheDocument();
  expect(screen.getByText("Plans awaiting your decision")).toBeInTheDocument();
  setShowAgents(false);
});
