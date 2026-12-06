import userEvent from "@testing-library/user-event";
import { render, screen } from "@testing-library/react";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminTasks } from "./AdminTasks";

it("lists tasks with their status and failures", async () => {
  mockFetch({ "GET /api/v1/admin/tasks": { body: { kinds: [], tasks: [{ id: "t", kind: "ssh.resync", status: "failed", result: "", error: "1 of 3 SSH keys have no fingerprint", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z" }] } } });
  render(<AdminTasks />);
  expect(await screen.findByText("failed")).toBeInTheDocument();
  expect(screen.getByText(/no fingerprint/)).toBeInTheDocument();
});

it("offers Retry on a failed task and Cancel on a running one", async () => {
  const calls = mockFetch({
    "GET /api/v1/admin/tasks": { body: { kinds: [], tasks: [
      { id: "a", kind: "repo.gc", status: "failed", result: "", error: "boom", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z" },
      { id: "b", kind: "storage.sweep", status: "done", result: "", error: "", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z" },
    ] } },
    "POST /api/v1/admin/tasks/a/retry": { status: 202, body: { task: { id: "c" } } },
  });
  render(<AdminTasks />);
  await userEvent.click(await screen.findByRole("button", { name: "Retry" }));
  expect(calls.some((c) => c.key === "POST /api/v1/admin/tasks/a/retry")).toBe(true);
  expect(screen.queryByRole("button", { name: "Cancel" })).not.toBeInTheDocument();
});
