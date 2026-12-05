import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setShowAgents } from "../lib/agentFeatures";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { AgentsPanel } from "./AgentsPanel";

const scout = { id: "1", slug: "scout", owner: "acme", sponsor: "daniel", client: "claude-code", paused: false };

beforeEach(() => setShowAgents(true));

it("lists Agents with Sponsor and state and flips the owner switch", async () => {
  const calls = mockFetch({
    "GET /api/v1/orgs/acme/agents": { body: { agents: [scout, { ...scout, id: "2", slug: "rover", paused: true }], enabled: true } },
    "PUT /api/v1/orgs/acme/agent-settings": { body: { enabled: false } },
  });
  render(<Router><AgentsPanel org="acme" me="daniel" /></Router>);
  expect(await screen.findByText("rover")).toBeInTheDocument();
  expect(screen.getAllByText("@daniel").length).toBe(2);
  expect(screen.getByText("paused")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("switch", { name: "Agents enabled" }));
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("PUT"))?.init?.body))).toEqual({ enabled: false });
  expect(screen.getByRole("button", { name: "New Agent" })).toBeDisabled();
});

it("shows an empty state, and hides management for non-owners", async () => {
  mockFetch({ "GET /api/v1/user/agents": { body: { agents: [], enabled: true } } });
  render(<Router><AgentsPanel me="daniel" canManage={false} /></Router>);
  expect(await screen.findByText("No Agents yet")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "New Agent" })).toBeNull();
});
