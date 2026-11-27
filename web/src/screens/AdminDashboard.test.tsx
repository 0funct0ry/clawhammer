import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminDashboard } from "./AdminDashboard";

const stats = { users: 3, orgs: 1, repos: 7, issues: 4, pulls: 2, sessions: 5, repo_bytes: 2048, db: "sqlite", version: "1.0", uptime_seconds: 120, goroutines: 9, heap_bytes: 1000, sys_bytes: 4000 };

it("shows real stats and starts a maintenance task that completes", async () => {
  let started = false;
  const calls = mockFetch({
    "GET /api/v1/admin/stats": { body: stats },
    "GET /api/v1/admin/tasks": () => ({ body: { kinds: ["repo.gc", "auth.sweep"], tasks: started ? [{ id: "t", kind: "repo.gc", status: "done", result: '{"message":"cleaned 7 repositories"}', error: "", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:01Z" }] : [] } }),
    "POST /api/v1/admin/tasks": () => { started = true; return { status: 202, body: {} }; },
  });
  render(<AdminDashboard />);
  expect(await screen.findByText("Repositories")).toBeInTheDocument();
  expect(screen.getByText("2.0 KB")).toBeInTheDocument();
  await userEvent.click(await screen.findByRole("button", { name: "repo.gc" }));
  expect(calls.some((c) => c.key === "POST /api/v1/admin/tasks")).toBe(true);
  expect(await screen.findByText("cleaned 7 repositories")).toBeInTheDocument();
  expect(screen.getByText("done")).toBeInTheDocument();
});
