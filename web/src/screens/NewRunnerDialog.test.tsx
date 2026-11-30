import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { mockFetch } from "../test-utils/mockFetch";
import { NewRunnerDialog } from "./NewRunnerDialog";

it("creates a token only on request and shows the command", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/o/r/runners/registration_tokens": { status: 201, body: { token: "cwrt_abc", id: "t1", scope: "repo", expires_at: "2026-01-02T00:00:00Z", command: "clawhammer runner register --url http://x --token cwrt_abc" } } });
  const onCreated = vi.fn();
  render(<NewRunnerDialog open base="/repos/o/r" onClose={() => {}} onCreated={onCreated} />);
  expect(calls).toHaveLength(0);
  await userEvent.click(screen.getByRole("button", { name: "Generate token" }));
  expect(await screen.findByLabelText("Register command")).toHaveValue("clawhammer runner register --url http://x --token cwrt_abc");
  expect(screen.getByText(/shown only once/)).toBeInTheDocument();
  expect(onCreated).toHaveBeenCalled();
});

it("forgets the token when reopened", async () => {
  mockFetch({ "POST /api/v1/user/runners/registration_tokens": { status: 201, body: { token: "cwrt_x", id: "t", scope: "owner", expires_at: "2026-01-02T00:00:00Z", command: "cmd cwrt_x" } } });
  const { rerender } = render(<NewRunnerDialog open base="/user" onClose={() => {}} onCreated={() => {}} />);
  await userEvent.click(screen.getByRole("button", { name: "Generate token" }));
  await screen.findByLabelText("Register command");
  rerender(<NewRunnerDialog open={false} base="/user" onClose={() => {}} onCreated={() => {}} />);
  rerender(<NewRunnerDialog open base="/user" onClose={() => {}} onCreated={() => {}} />);
  expect(screen.queryByLabelText("Register command")).toBeNull();
});

it("shows a refusal", async () => {
  mockFetch({ "POST /api/v1/runners/registration_tokens": { status: 403, body: { detail: "you cannot manage Runners here" } } });
  render(<NewRunnerDialog open base="" onClose={() => {}} onCreated={() => {}} />);
  await userEvent.click(screen.getByRole("button", { name: "Generate token" }));
  expect(await screen.findByText("you cannot manage Runners here")).toBeInTheDocument();
});
