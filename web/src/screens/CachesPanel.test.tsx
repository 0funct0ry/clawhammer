import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { CachesPanel } from "./CachesPanel";

const at = "2026-01-01T00:00:00Z";

it("shows usage against the quota and deletes one entry after confirmation", async () => {
  let rows = [{ id: "1", key: "go-abc", scope: "refs/heads/main", size: 2048, created_at: at, last_used_at: at }];
  const calls = mockFetch({
    "GET /api/v1/repos/d/a/caches": () => ({ body: { caches: rows, used_bytes: 2048, quota_bytes: 4096 } }),
    "DELETE /api/v1/repos/d/a/caches/1": () => { rows = []; return { status: 204 }; },
  });
  render(<CachesPanel owner="d" repo="a" />);
  expect(await screen.findByText("go-abc")).toBeInTheDocument();
  expect(screen.getByRole("progressbar", { name: "Cache usage" })).toHaveAttribute("aria-valuenow", "50");
  expect(screen.getByText("2 KiB of 4 KiB used")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Delete go-abc" }));
  await userEvent.click(screen.getByRole("button", { name: "Delete cache" }));
  expect(await screen.findByText("No caches yet")).toBeInTheDocument();
  expect(calls.some((c) => c.key === "DELETE /api/v1/repos/d/a/caches/1")).toBe(true);
});

it("deletes all caches", async () => {
  const calls = mockFetch({
    "GET /api/v1/repos/d/a/caches": { body: { caches: [{ id: "1", key: "k", scope: "s", size: 1, created_at: at, last_used_at: at }], used_bytes: 1, quota_bytes: 10 } },
    "DELETE /api/v1/repos/d/a/caches": { status: 204 },
  });
  render(<CachesPanel owner="d" repo="a" />);
  await userEvent.click(await screen.findByRole("button", { name: "Delete all caches" }));
  await userEvent.click(screen.getByRole("button", { name: "Delete all" }));
  expect(calls.some((c) => c.key === "DELETE /api/v1/repos/d/a/caches")).toBe(true);
});

it("shows a refusal", async () => {
  mockFetch({ "GET /api/v1/repos/d/a/caches": { status: 403, body: { detail: "admin access is required" } } });
  render(<CachesPanel owner="d" repo="a" />);
  expect(await screen.findByRole("alert")).toHaveTextContent("admin access is required");
});
