import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setShowAgents } from "../lib/agentFeatures";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { AgentProfile } from "./AgentProfile";

const agent = { id: "1", slug: "scout", owner: "daniel", sponsor: "daniel", client: "claude-code", provider: "anthropic", model: "claude", capabilities: ["read", "push"], description: "", paused: false };

it("shows the Sponsor, capabilities and lets a Sponsor pause", async () => {
  setShowAgents(true);
  const calls = mockFetch({
    "GET /api/v1/agents/scout": { body: { agent, can_manage: true } },
    "GET /api/v1/agents/scout/tokens": { body: { tokens: [] } },
    "POST /api/v1/agents/scout/pause": { body: { agent: { ...agent, paused: true } } },
  });
  render(<Router><AgentProfile owner="daniel" slug="scout" /></Router>);
  expect(await screen.findByText(/sponsored by @daniel/)).toBeInTheDocument();
  expect(screen.getByText("push")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Pause" }));
  expect(calls.some((c) => c.key === "POST /api/v1/agents/scout/pause")).toBe(true);
});

it("is a 404 when agent features are off", () => {
  setShowAgents(false);
  mockFetch({});
  render(<Router><AgentProfile owner="daniel" slug="scout" /></Router>);
  expect(screen.queryByText(/sponsored by/)).toBeNull();
  setShowAgents(true);
});

it("is a 404 for an unknown Agent", async () => {
  setShowAgents(true);
  mockFetch({});
  render(<Router><AgentProfile owner="daniel" slug="nobody" /></Router>);
  await screen.findByText(/not found|404|couldn/i);
});
