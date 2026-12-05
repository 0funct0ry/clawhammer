import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { TokensPanel } from "./TokensPanel";

const tok = { id: "1", name: "laptop", prefix: "cwh_pat_ab12", scopes: ["repo:read"], repo_ids: null, expires_at: null, last_used_at: null, created_at: "2026-01-01T00:00:00Z" };

it("lists tokens without secrets, and revokes after confirmation", async () => {
  let list = [tok];
  const calls = mockFetch({
    "GET /api/v1/user/tokens": () => ({ body: { tokens: list } }),
    "DELETE /api/v1/user/tokens/1": () => { list = []; return { status: 204 }; },
  });
  render(<TokensPanel />);
  expect(await screen.findByText("laptop")).toBeInTheDocument();
  expect(screen.getByText("cwh_pat_ab12…")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Revoke laptop" }));
  await userEvent.click(screen.getByRole("button", { name: "Revoke token" }));
  expect(await screen.findByText("No tokens yet")).toBeInTheDocument();
  expect(calls.some((c) => c.key === "DELETE /api/v1/user/tokens/1")).toBe(true);
});

it("reveals the secret once after creating", async () => {
  mockFetch({
    "GET /api/v1/user/tokens": { body: { tokens: [] } },
    "POST /api/v1/user/tokens": { status: 201, body: { token: tok, secret: "cwh_pat_SECRET" } },
  });
  render(<TokensPanel />);
  await userEvent.click(await screen.findByRole("button", { name: "New token" }));
  await userEvent.type(screen.getByLabelText("Name"), "laptop");
  await userEvent.click(screen.getByRole("button", { name: "Create token" }));
  expect(await screen.findByLabelText("Token")).toHaveValue("cwh_pat_SECRET");
});

it("offers 'Use with an agent' only when the server has MCP enabled", async () => {
  mockFetch({ "GET /api/v1/user/tokens": { body: { tokens: [] } }, "GET /api/v1/meta": { body: { version: "x", commit: "y", features: { agents: false }, mcp: { enabled: true, path: "/mcp" } } } });
  render(<TokensPanel />);
  await userEvent.click(await screen.findByRole("button", { name: "Use with an agent" }));
  expect(screen.getByRole("dialog", { name: "Use with an agent" })).toBeInTheDocument();
});
