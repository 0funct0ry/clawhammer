import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { mockFetch } from "../test-utils/mockFetch";
import { UseWithAgentDialog } from "./UseWithAgentDialog";

const snip = () => (screen.getByLabelText("Run once in your terminal") as HTMLInputElement).value;
const open = () => render(<UseWithAgentDialog open onClose={() => {}} serverUrl="https://git.example.com" />);

it("previews a snippet with the placeholder and follows the transport and toolsets", async () => {
  open();
  expect(screen.getByLabelText("Run once in your terminal")).toHaveValue('claude mcp add --transport http clawhammer "https://git.example.com/mcp?readonly=1" --header "Authorization: Bearer <YOUR_TOKEN>"');
  await userEvent.click(screen.getByRole("radio", { name: "stdio" }));
  expect(snip()).toContain("-- clawhammer mcp --read-only");
  await userEvent.click(screen.getByLabelText("issues"));
  expect(snip()).toContain("--toolsets issues");
});

it("generates a token with the preset's scopes, inlines it once and locks the permissions", async () => {
  const onCreated = vi.fn();
  const calls = mockFetch({ "POST /api/v1/user/tokens": { status: 201, body: { token: { id: "1", name: "mcp-claude-code" }, secret: "cwh_pat_SECRET" } } });
  render(<UseWithAgentDialog open onClose={() => {}} serverUrl="https://git.example.com" onCreated={onCreated} />);
  await userEvent.click(screen.getByRole("combobox", { name: "Permissions" }));
  await userEvent.click(screen.getByRole("option", { name: "Read & write" }));
  await userEvent.click(screen.getByRole("button", { name: "Generate token and snippet" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("shown once");
  expect(snip()).toContain("Bearer cwh_pat_SECRET");
  const body = JSON.parse(String(calls[0].init?.body));
  expect(body).toMatchObject({ name: "mcp-claude-code", scopes: ["mcp", "repo:read", "repo:write", "issues:write", "pipelines:write"] });
  expect(Date.parse(body.expires_at)).toBeGreaterThan(Date.now());
  expect(body.repo_ids).toBeUndefined();
  expect(onCreated).toHaveBeenCalled();
  expect(screen.queryByRole("button", { name: "Generate token and snippet" })).toBeNull();
});

it("shows the server's error", async () => {
  mockFetch({ "POST /api/v1/user/tokens": { status: 422, body: { rule: "token.scopes", detail: "nope" } } });
  open();
  await userEvent.click(screen.getByRole("button", { name: "Generate token and snippet" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("nope");
});
