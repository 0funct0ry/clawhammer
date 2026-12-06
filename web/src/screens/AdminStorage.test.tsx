import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminStorage } from "./AdminStorage";

const storage = { repos: 2, repo_bytes: 1048576, orphans: 1, artifacts: { count: 4, bytes: 2048, expired_count: 1, expired_bytes: 512 } };
const repos = { "GET /api/v1/admin/repos": { body: { total: 0, repos: [] } } };

it("shows disk usage and orphaned directories", async () => {
  mockFetch({ "GET /api/v1/admin/storage": { body: storage }, ...repos });
  render(<AdminStorage />);
  expect(await screen.findByText("1.0 MB")).toBeInTheDocument();
  expect(screen.getByText("Orphaned directories")).toBeInTheDocument();
});

it("shows Artifact usage and starts a purge", async () => {
  const calls = mockFetch({ "GET /api/v1/admin/storage": { body: storage }, "POST /api/v1/admin/storage/purge": { status: 202, body: { task: { id: "t" } } }, ...repos });
  render(<AdminStorage />);
  expect(await screen.findByText("Expired, not yet purged")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Purge expired" }));
  expect(await screen.findByText(/Purge started/)).toBeInTheDocument();
  expect(calls.some((c) => c.key === "POST /api/v1/admin/storage/purge")).toBe(true);
});
