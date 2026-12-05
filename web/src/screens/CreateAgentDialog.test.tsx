import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { mockFetch } from "../test-utils/mockFetch";
import { CreateAgentDialog } from "./CreateAgentDialog";

const agent = { id: "1", slug: "scout", sponsor: "daniel", capabilities: [], paused: false };

it("creates the Agent with its Sponsor and capabilities, then mints a token", async () => {
  const calls = mockFetch({
    "POST /api/v1/orgs/acme/agents": { status: 201, body: { agent } },
    "POST /api/v1/agents/scout/tokens": { status: 201, body: { secret: "cwh_agt_x" } },
  });
  const onCreated = vi.fn();
  render(<CreateAgentDialog open org="acme" me="daniel" onClose={() => {}} onCreated={onCreated} />);
  expect(screen.getByRole("button", { name: "Next" })).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Handle"), "scout");
  await userEvent.click(screen.getByRole("button", { name: "Next" }));
  expect(screen.getByLabelText("merge")).not.toBeChecked();
  expect(screen.getByLabelText("push")).toBeChecked();
  await userEvent.click(screen.getByLabelText("push"));
  await userEvent.click(screen.getByRole("button", { name: "Create Agent" }));
  await waitFor(() => expect(onCreated).toHaveBeenCalledWith(agent, "cwh_agt_x"));
  const body = JSON.parse(String(calls.find((c) => c.key === "POST /api/v1/orgs/acme/agents")?.init?.body));
  expect(body.sponsor).toBe("daniel");
  expect(body.slug).toBe("scout");
  expect(body.capabilities).not.toContain("push");
});

it("a personal Agent posts to /user/agents and shows the server's error", async () => {
  mockFetch({ "POST /api/v1/user/agents": { status: 409, body: { rule: "slug.taken", detail: "that name is already taken" } } });
  render(<CreateAgentDialog open me="daniel" onClose={() => {}} onCreated={() => {}} />);
  await userEvent.type(screen.getByLabelText("Handle"), "scout");
  await userEvent.click(screen.getByRole("button", { name: "Next" }));
  await userEvent.click(screen.getByRole("button", { name: "Create Agent" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("already taken");
});
