import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { mockFetch } from "../test-utils/mockFetch";
import { NewTokenDialog } from "./NewTokenDialog";

it("creates a token with the chosen scopes and hands back the secret", async () => {
  const calls = mockFetch({ "POST /api/v1/user/tokens": { status: 201, body: { token: { id: "1", name: "laptop" }, secret: "cwh_pat_x" } } });
  const onCreated = vi.fn();
  render(<NewTokenDialog open onClose={() => {}} onCreated={onCreated} />);
  expect(screen.getByRole("button", { name: "Create token" })).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Name"), "laptop");
  await userEvent.click(screen.getByLabelText("repo:write")); // untick
  await userEvent.click(screen.getByLabelText("mcp"));
  await userEvent.click(screen.getByRole("button", { name: "Create token" }));
  expect(onCreated).toHaveBeenCalledWith({ id: "1", name: "laptop" }, "cwh_pat_x");
  const body = JSON.parse(String(calls[0].init?.body));
  expect(body).toMatchObject({ name: "laptop", scopes: ["repo:read", "mcp"] });
  expect(Date.parse(body.expires_at)).toBeGreaterThan(Date.now()); // default 90 days
  expect(body.repo_ids).toBeUndefined();
});

it("shows the server's error", async () => {
  mockFetch({ "POST /api/v1/user/tokens": { status: 422, body: { rule: "token.scopes", detail: "choose at least one scope" } } });
  render(<NewTokenDialog open onClose={() => {}} onCreated={() => {}} />);
  await userEvent.type(screen.getByLabelText("Name"), "x");
  await userEvent.click(screen.getByRole("button", { name: "Create token" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("choose at least one scope");
});
