import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { JobPage } from "./JobPage";

const job = (over = {}) => ({
  job: { id: "J1", key: "build", name: "build", instance_id: "build", check: "ci/build", attempt: 1, status: "completed", conclusion: "success",
    steps: [{ idx: 0, name: "compile", status: "completed", conclusion: "success" }], ...over },
  run_number: 7, attempt: 1, log_lines: 2, log_truncated: false, logs_expired: false,
});
const lines = { lines: [{ n: 1, step: -1, ts: "", stream: "stdout", text: "pull" }, { n: 2, step: 0, ts: "", stream: "stdout", text: "ok" }], next: 2, complete: true };

it("shows a finished Job with a collapsed passing Step and a download link", async () => {
  mockFetch({ "GET /api/v1/jobs/J1": { body: job() }, "GET /api/v1/jobs/J1/logs": { body: lines } });
  render(<Router><JobPage owner="o" repo="r" n="7" jobId="J1" /></Router>);
  await waitFor(() => expect(screen.getByText("success")).toBeInTheDocument());
  expect(screen.getByRole("link", { name: "Download logs" })).toHaveAttribute("href", "/api/v1/jobs/J1/logs.txt?attempt=1");
  expect(screen.getByRole("link", { name: /Run #7/ })).toHaveAttribute("href", "/o/r/runs/7");
  expect(screen.queryByText("ok")).toBeNull();
});

it("offers an attempt switcher after a retry", async () => {
  const calls = mockFetch({
    "GET /api/v1/jobs/J1": { body: { ...job({ attempt: 2 }), attempt: 2 } },
    "GET /api/v1/jobs/J1/logs": { body: lines },
  });
  render(<Router><JobPage owner="o" repo="r" n="7" jobId="J1" /></Router>);
  const g = await screen.findByRole("group", { name: "Attempt" });
  await userEvent.click(g.querySelectorAll("button")[0]);
  await waitFor(() => expect(calls.some((c) => c.key.endsWith("/logs"))).toBe(true));
  expect(g.querySelectorAll("button")[0]).toHaveAttribute("aria-pressed", "true");
});

it("reports a load failure", async () => {
  mockFetch({});
  render(<Router><JobPage owner="o" repo="r" n="7" jobId="J1" /></Router>);
  expect(await screen.findByRole("alert")).toHaveTextContent("Could not load");
});
