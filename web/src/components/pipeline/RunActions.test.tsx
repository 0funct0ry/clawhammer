import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import type { RunJson } from "../../lib/runs";
import { RunActions } from "./RunActions";

const run = (over: Partial<RunJson> = {}): RunJson => ({ id: "R", number: 5, pipeline: "ci", pipeline_name: "ci", title: "", trigger: "push", ref: "", sha: "", status: "running", conclusion: "", approval: "none", created_at: "", ...over });

it("cancels a live Run after confirming", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/o/r/runs/5/cancel": { body: {} } });
  const changed = vi.fn();
  render(<Router><RunActions owner="o" repo="r" run={run()} canWrite onChange={changed} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.getByRole("dialog", { name: "Cancel this Run?" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Cancel Run" }));
  await waitFor(() => expect(changed).toHaveBeenCalled());
  expect(calls.some((c) => c.key === "POST /api/v1/repos/o/r/runs/5/cancel")).toBe(true);
});

it("re-runs only the failed Jobs and opens the new Run", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/o/r/runs/5/rerun": { status: 201, body: { number: 6 } } });
  render(<Router><RunActions owner="o" repo="r" run={run({ status: "completed", conclusion: "failure" })} canWrite onChange={() => {}} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Re-run" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Re-run failed Jobs" }));
  await userEvent.click(screen.getByRole("button", { name: "Start new Run" }));
  await waitFor(() => expect(calls.find((c) => c.key.endsWith("/rerun"))?.init?.body).toBe(JSON.stringify({ failed_only: true })));
  await waitFor(() => expect(window.location.pathname).toBe("/o/r/runs/6"));
});

it("offers Reject instead of Re-run for a gated Run, and nothing to readers", () => {
  const { rerender, container } = render(<Router><RunActions owner="o" repo="r" run={run({ status: "queued", approval: "required" })} canWrite onChange={() => {}} /></Router>);
  expect(screen.getByRole("button", { name: "Reject" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Re-run" })).toBeNull();
  rerender(<Router><RunActions owner="o" repo="r" run={run()} canWrite={false} onChange={() => {}} /></Router>);
  expect(container.querySelector("button")).toBeNull();
});
