import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import type { Mirror } from "../lib/migrations";
import { MirrorsPanel } from "./MirrorsPanel";

const mirror = (o: Partial<Mirror> = {}): Mirror => ({ id: "x1", repo_id: "r", direction: "pull", provider: "git", url: "https://example.com/o/r.git", username: "", enabled: true, status: "idle", interval: 28800, next_sync_at: null, last_sync_at: "2026-01-01T00:00:00Z", last_duration_ms: 5, consecutive_failures: 0, last_error: "", last_result: null, sync_on_push: true, prune: true, credential_set: false, public_key: "", ssh_host_key: "", ...o });
const base = "/api/v1/repos/daniel/atlas";

it("shows an empty state", async () => {
  mockFetch({ [`GET ${base}/mirrors`]: { body: { items: [] } } });
  render(<MirrorsPanel base="/repos/daniel/atlas" />);
  expect(await screen.findByText("No Mirrors yet")).toBeInTheDocument();
});

it("shows a failing Mirror's error and failure count, and syncs it now", async () => {
  const calls = mockFetch({
    [`GET ${base}/mirrors`]: { body: { items: [mirror({ status: "failed", consecutive_failures: 3, last_error: "fetching: timeout" })] } },
    [`POST ${base}/mirrors/x1/sync`]: { status: 202, body: {} },
  });
  render(<MirrorsPanel base="/repos/daniel/atlas" />);
  expect(await screen.findByRole("alert")).toHaveTextContent("3 failed syncs: fetching: timeout");
  await userEvent.click(screen.getByRole("button", { name: /Sync .* now/ }));
  await waitFor(() => expect(calls.some((c) => c.key === `POST ${base}/mirrors/x1/sync`)).toBe(true));
});

it("confirms before removing, and offers Trust new key after a host-key change", async () => {
  const calls = mockFetch({
    [`GET ${base}/mirrors`]: { body: { items: [mirror({ direction: "push", status: "failed", last_error: "the SSH host key changed: refusing" })] } },
    [`DELETE ${base}/mirrors/x1`]: { status: 204 },
  });
  render(<MirrorsPanel base="/repos/daniel/atlas" />);
  expect(await screen.findByRole("button", { name: "Trust new key" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: /Remove/ }));
  expect(calls.some((c) => c.key.startsWith("DELETE"))).toBe(false);
  await userEvent.click(screen.getByRole("button", { name: "Remove Mirror" }));
  await waitFor(() => expect(calls.some((c) => c.key === `DELETE ${base}/mirrors/x1`)).toBe(true));
});
