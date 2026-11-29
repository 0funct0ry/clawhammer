import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { PullChecks } from "./PullChecks";

const job = (id: string, key: string, concl: string) => ({ id, key, instance_id: key, name: key, check: `ci/${key}`, attempt: 1, status: "completed", conclusion: concl,
  started_at: "2026-01-01T00:00:00Z", finished_at: "2026-01-01T00:01:12Z", steps: [{ idx: 0, name: "run", status: "completed", conclusion: concl }] });
const run = (over = {}) => ({ id: "R1", number: 4, pipeline: "ci", pipeline_name: "ci", title: "t", trigger: "pr", ref: "r", sha: "abc", status: "completed", conclusion: "failure",
  approval: "none", created_at: "", jobs: [job("J1", "build", "success"), job("J2", "test", "failure")], ...over });
const logs = { lines: [{ n: 1, step: 0, ts: "", stream: "stderr", text: "FAIL: TestX" }], next: 1, complete: true };

function setup(doc: unknown) {
  return mockFetch({ "GET /api/v1/repos/o/r/pulls/9/checks": { body: doc }, "GET /api/v1/jobs/J2/logs": { body: logs }, "GET /api/v1/jobs/J1/logs": { body: { lines: [], next: 0, complete: true } },
    "POST /api/v1/repos/o/r/runs/4/approve": { body: {} } });
}

it("lists Pipelines and Jobs, flags required ones and opens the failing Job's log", async () => {
  setup({ sha: "abc", pipelines: [run()], required: [{ check: "ci/test", state: "failed", text: "ci/test failed", link: "/o/r/runs/4/jobs/J2" }] });
  render(<Router><PullChecks owner="o" repo="r" number={9} /></Router>);
  expect(await screen.findByText("FAIL: TestX")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "ci/test failed" })).toHaveAttribute("href", "/o/r/runs/4/jobs/J2");
  expect(screen.getByRole("link", { name: "View Run" })).toHaveAttribute("href", "/o/r/runs/4");
  expect(screen.getAllByText("Required")).toHaveLength(1);
  expect(screen.getAllByText("1m 12s").length).toBeGreaterThan(0);
});

it("selects another Job", async () => {
  setup({ sha: "abc", pipelines: [run()], required: [] });
  render(<Router><PullChecks owner="o" repo="r" number={9} /></Router>);
  await screen.findByText("FAIL: TestX");
  await userEvent.click(screen.getByRole("button", { name: /build/ }));
  await waitFor(() => expect(screen.queryByText("FAIL: TestX")).toBeNull());
});

it("offers Approve and run for a gated fork Run", async () => {
  const calls = setup({ sha: "abc", pipelines: [run({ status: "queued", conclusion: "", approval: "required", jobs: [] })], required: [] });
  render(<Router><PullChecks owner="o" repo="r" number={9} /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Approve and run" }));
  await waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/repos/o/r/runs/4/approve")).toBe(true));
});

it("shows empty states without Runs", async () => {
  setup({ sha: "abc", pipelines: [], required: [] });
  render(<Router><PullChecks owner="o" repo="r" number={9} /></Router>);
  expect(await screen.findByText("No checks yet")).toBeInTheDocument();
  expect(screen.getByText(/No checks have run/)).toBeInTheDocument();
});
