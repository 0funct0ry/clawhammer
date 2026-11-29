import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import type { JobJson } from "../../lib/runs";
import { RunJobPanel } from "./RunJobPanel";

class FakeES { addEventListener() {} close() {} onerror: (() => void) | null = null }
beforeEach(() => { vi.stubGlobal("EventSource", FakeES); });

const job = (id: string, over: Partial<JobJson> = {}): JobJson => ({ id, key: "test", instance_id: `test[${id}]`, name: `test (${id})`, check: "", attempt: 1, status: "completed", conclusion: "success", steps: [], ...over });
const logs = (text: string) => ({ body: { lines: [{ n: 1, step: 0, ts: "", stream: "stdout", text }], next: 1, complete: true } });

it("shows the failed matrix instance first and switches instances", async () => {
  mockFetch({ "GET /api/v1/jobs/A/logs": logs("log of A"), "GET /api/v1/jobs/B/logs": logs("log of B") });
  render(<Router><RunJobPanel owner="o" repo="r" n={3} instances={[job("A"), job("B", { conclusion: "failure" })]} /></Router>);
  expect(await screen.findByText("log of B")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Open Job page" })).toHaveAttribute("href", "/o/r/runs/3/jobs/B");
  await userEvent.click(screen.getByRole("button", { name: /test \(A\)/ }));
  await waitFor(() => expect(screen.getByRole("link", { name: "Open Job page" })).toHaveAttribute("href", "/o/r/runs/3/jobs/A"));
});

it("shows the stuck-queue hint", async () => {
  mockFetch({ "GET /api/v1/jobs/A/logs": logs("x") });
  render(<Router><RunJobPanel owner="o" repo="r" n={3} instances={[job("A", { status: "queued", conclusion: "", hint: "No Runner with labels [gpu]" })]} /></Router>);
  expect(await screen.findByText("No Runner with labels [gpu]")).toBeInTheDocument();
});
