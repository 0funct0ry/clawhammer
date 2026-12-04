import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import type { Migration } from "../lib/migrations";
import { MigrationProgress } from "./MigrationProgress";

const mig = (o: Partial<Migration> = {}): Migration => ({ id: "m1", repo_id: "r", provider: "github", source_url: "", source_owner: "o", source_name: "atlas", items: [], as_mirror: false, interval: 0, visibility: "private", status: "running", phase: "issues", progress: { issues: { done: 5, total: 40 } }, warnings: null, warning_count: 0, error: "", token_login: "", has_credential: true, created_at: "2026-01-01T00:00:00Z", started_at: null, finished_at: null, ...o });

it("shows per-phase progress and offers Cancel while running", async () => {
  const calls = mockFetch({ "GET /api/v1/migrations/m1": { body: mig() }, "POST /api/v1/migrations/m1/cancel": { status: 204 } });
  render(<MigrationProgress id="m1" pollMs={100000} />);
  expect(await screen.findByText("issues: 5 of 40")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Cancel and delete it" }));
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("POST"))!.init?.body))).toEqual({ delete_repo: true });
});

it("shows the error and Retry for a failed migration", async () => {
  const calls = mockFetch({ "GET /api/v1/migrations/m1": { body: mig({ status: "failed", error: "rate limited" }) }, "POST /api/v1/migrations/m1/retry": { status: 202, body: {} } });
  render(<MigrationProgress id="m1" />);
  expect(await screen.findByRole("alert")).toHaveTextContent("rate limited");
  await userEvent.click(screen.getByRole("button", { name: "Retry" }));
  expect(calls.some((c) => c.key === "POST /api/v1/migrations/m1/retry")).toBe(true);
});
