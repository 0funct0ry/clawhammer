import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { AgentTokensPanel } from "./AgentTokensPanel";

const tok = { id: "t1", name: "laptop", prefix: "cwh_agt_ab12", scopes: ["repo:read", "mcp"], last_used_at: null };

it("lists tokens, reveals a new secret once and revokes", async () => {
  const calls = mockFetch({
    "GET /api/v1/agents/scout/tokens": { body: { tokens: [tok] } },
    "POST /api/v1/agents/scout/tokens": { status: 201, body: { secret: "cwh_agt_SECRET" } },
    "DELETE /api/v1/agents/scout/tokens/t1": { status: 204 },
  });
  render(<AgentTokensPanel slug="scout" />);
  expect(await screen.findByText("laptop")).toBeInTheDocument();
  expect(screen.getByText("repo:read, mcp")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "New token" }));
  expect(await screen.findByDisplayValue("cwh_agt_SECRET")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Done" }));
  expect(screen.queryByDisplayValue("cwh_agt_SECRET")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Revoke laptop" }));
  expect(calls.some((c) => c.key === "DELETE /api/v1/agents/scout/tokens/t1")).toBe(true);
});
