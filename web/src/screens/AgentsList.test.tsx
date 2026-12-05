import { render, screen } from "@testing-library/react";
import { setShowAgents } from "../lib/agentFeatures";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { AgentsList } from "./AgentsList";

it("lists the Agents of an Organization with links to their profiles", async () => {
  setShowAgents(true);
  mockFetch({ "GET /api/v1/orgs/acme/agents": { body: { agents: [{ id: "1", slug: "scout", owner: "acme", sponsor: "daniel", client: "codex", paused: false }] } } });
  render(<Router><AgentsList owner="acme" /></Router>);
  expect(await screen.findByText("sponsored by @daniel")).toBeInTheDocument();
  expect(screen.getByRole("link")).toHaveAttribute("href", "/acme/-/agents/scout");
});

it("shows an empty state, and is absent when agent features are off", async () => {
  setShowAgents(true);
  mockFetch({ "GET /api/v1/user/agents": { body: { agents: [] } } });
  const { unmount } = render(<Router><AgentsList /></Router>);
  expect(await screen.findByText("No Agents yet")).toBeInTheDocument();
  unmount();
  setShowAgents(false);
  render(<Router><AgentsList /></Router>);
  expect(screen.queryByText("No Agents yet")).toBeNull();
  setShowAgents(true);
});
