import { render, screen } from "@testing-library/react";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminTasks } from "./AdminTasks";

it("lists tasks with their status and failures", async () => {
  mockFetch({ "GET /api/v1/admin/tasks": { body: { kinds: [], tasks: [{ id: "t", kind: "ssh.resync", status: "failed", result: "", error: "1 of 3 SSH keys have no fingerprint", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z" }] } } });
  render(<AdminTasks />);
  expect(await screen.findByText("failed")).toBeInTheDocument();
  expect(screen.getByText(/no fingerprint/)).toBeInTheDocument();
});
