import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { RunPage } from "./RunPage";

class FakeES { addEventListener() {} close() {} onerror: (() => void) | null = null }
beforeEach(() => { vi.stubGlobal("EventSource", FakeES); });

const job = (id: string, key: string, status: string, conclusion: string, needs: string[] = []) => ({ id, key, instance_id: id, name: key, check: "", attempt: 1, status, conclusion, needs: JSON.stringify(needs), steps: [{ idx: 0, name: "run", status: "completed", conclusion: concl(conclusion) }] });
const concl = (c: string) => (c === "" ? "success" : c === "success" ? "failure" : c);
const run = (over = {}) => ({ id: "R", number: 3, pipeline: "ci", pipeline_name: "CI", title: "Fix tests", trigger: "push", ref: "refs/heads/main", sha: "abcdef1234", status: "completed", conclusion: "failure",
  approval: "none", created_at: "2026-01-01T00:00:00Z", started_at: "2026-01-01T00:00:00Z", completed_at: "2026-01-01T00:01:00Z", can_write: true,
  source: "version: 1\njobs: {}\n", pipeline_format: "yaml", jobs: [job("J1", "build", "completed", "success"), job("J2", "test", "completed", "failure", ["build"])], ...over });
const logs = (t: string) => ({ body: { lines: [{ n: 1, step: 0, ts: "", stream: "stdout", text: t }], next: 1, complete: true } });
const routes = (r: unknown) => ({ "GET /api/v1/repos/o/r/runs/3": { body: r }, "GET /api/v1/jobs/J1/logs": logs("build log"), "GET /api/v1/jobs/J2/logs": logs("test log") });

it("shows header, trigger line, stat cards and the failing Job's log", async () => {
  mockFetch(routes(run()));
  render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  expect(await screen.findByText("test log")).toBeInTheDocument();
  expect(screen.getByRole("heading", { name: /Fix tests/ })).toHaveTextContent("CI #3");
  expect(screen.getByText(/Embedded Runner, Docker/)).toBeInTheDocument();
  expect(screen.getByText("1 of 2 passed")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Re-run" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: /Job build, success/ })).toBeInTheDocument();
});

it("selects a Job from the graph and shows the frozen Pipeline source tab", async () => {
  mockFetch(routes(run()));
  render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  await screen.findByText("test log");
  await userEvent.click(screen.getByRole("button", { name: /Job build/ }));
  expect(await screen.findByText("build log")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("tab", { name: "Pipeline source" }));
  await waitFor(() => expect(document.body.textContent).toContain("version: 1"));
});

it("collapses matrix Jobs to a ×N node with a status mix", async () => {
  mockFetch(routes(run({ jobs: [job("M1", "test", "completed", "success"), job("M2", "test", "running", "")], status: "running", conclusion: "" })));
  render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  expect(await screen.findByText("×2")).toBeInTheDocument();
  expect(screen.getByText("1 success · 1 running")).toBeInTheDocument();
});

it("shows the approval banner and approves", async () => {
  const calls = mockFetch({ ...routes(run({ status: "queued", conclusion: "", approval: "required", queued_reason: "waiting for approval", jobs: [job("J1", "build", "blocked", "")] })), "POST /api/v1/repos/o/r/runs/3/approve": { body: {} } });
  render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Approve and run" }));
  await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Approve and run" }));
  await waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/repos/o/r/runs/3/approve")).toBe(true));
  expect(screen.getByRole("button", { name: "Reject" })).toBeInTheDocument();
});

it("shows the queue hints and the runtime banner", async () => {
  mockFetch(routes(run({ status: "queued", conclusion: "", runner_notice: "No container runtime reachable at /x", queued_reason: "waiting for #2", jobs: [{ ...job("J1", "build", "queued", ""), hint: "No Runner with labels [gpu]" }] })));
  render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  expect((await screen.findAllByText("No Runner with labels [gpu]")).length).toBeGreaterThan(0);
  expect(screen.getByText(/No container runtime reachable at \/x/)).toBeInTheDocument();
  expect(screen.getByText(/waiting for #2/)).toBeInTheDocument();
});

it("hides actions from readers and reports a load failure", async () => {
  mockFetch(routes(run({ can_write: false })));
  const { unmount } = render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  await screen.findByText("test log");
  expect(screen.queryByRole("button", { name: "Re-run" })).toBeNull();
  unmount();
  mockFetch({});
  render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  expect(await screen.findByRole("alert")).toHaveTextContent("Could not load this Run");
});

it("shows the Artifacts count and tab with a download link", async () => {
  mockFetch({ ...routes(run()), "GET /api/v1/repos/o/r/runs/3/artifacts": { body: { artifacts: [
    { id: "A1", name: "dist", job_id: "J1", job_key: "build", size: 2048, file_count: 3, sha256: "h", status: "available", created_at: "2026-01-01T00:00:00Z" },
  ] } } });
  render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  await screen.findByText("test log");
  await userEvent.click(screen.getByRole("tab", { name: "Artifacts" }));
  expect(await screen.findByRole("link", { name: "Download dist" })).toHaveAttribute("href", "/api/v1/artifacts/A1/download");
  expect(screen.getByLabelText("Run summary")).toHaveTextContent("Artifacts1");
});

const bundle = (errors: number) => ({ schema: "clawhammer.failures/v1", run: { id: "R", number: 3, sha: "abcdef1234", ref: "refs/heads/main" }, summary: { failed: errors, errors, warnings: 0, notes: 0, truncated: 0 },
  jobs: [{ key: "test", job_id: "J2", conclusion: "failure", exit_code: 1, summary: { failed: errors, errors, warnings: 0, notes: 0, truncated: 0 },
    failures: errors ? [{ tool: "go-test", severity: "error", kind: "test", test: "TestRetry", path: "a_test.go", line: 4, message: "expected 5", fingerprint: "f", first_seen_run: 3, log_ref: { job_id: "J2", lines: [1, 1] } }] : [] }] });

it("shows the Failures tab with a count when the Run has findings", async () => {
  mockFetch({ ...routes(run()), "GET /api/v1/repos/o/r/runs/3/failures": { body: bundle(1) } });
  render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  const tab = await screen.findByRole("tab", { name: /Failures/ });
  expect(tab).toHaveTextContent("1");
  await userEvent.click(tab);
  expect(await screen.findByText("TestRetry")).toBeInTheDocument();
  expect(screen.getByText("new")).toBeInTheDocument();
});

it("hides the Failures tab when there are no findings", async () => {
  mockFetch({ ...routes(run()), "GET /api/v1/repos/o/r/runs/3/failures": { body: bundle(0) } });
  render(<Router><RunPage owner="o" repo="r" n="3" /></Router>);
  await screen.findByText("test log");
  expect(screen.queryByRole("tab", { name: /Failures/ })).toBeNull();
});
