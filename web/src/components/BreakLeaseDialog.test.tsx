import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { mockFetch } from "../test-utils/mockFetch";
import { BreakLeaseDialog } from "./BreakLeaseDialog";
import type { Lease } from "../lib/leases";

const lease: Lease = { id: "L1", repo_id: "r", holder_id: "h", holder: "scout", target_kind: "issue", target: "42", acquired_at: "", expires_at: "2099-01-01T00:00:00Z", renew_count: 0 };

it("renders nothing without a Lease", () => {
  render(<BreakLeaseDialog owner="o" repo="r" lease={null} onClose={() => {}} onBroken={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
});

it("confirms before breaking, then reports success", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/o/r/leases/L1/break": { body: {} } });
  const onBroken = vi.fn(), onClose = vi.fn();
  render(<BreakLeaseDialog owner="o" repo="r" lease={lease} onClose={onClose} onBroken={onBroken} />);
  expect(screen.getByRole("dialog", { name: "Break Lease" })).toHaveTextContent("@scout holds #42");
  expect(calls).toHaveLength(0);
  await userEvent.click(screen.getByRole("button", { name: "Break Lease" }));
  await vi.waitFor(() => expect(onBroken).toHaveBeenCalled());
  expect(onClose).toHaveBeenCalled();
});

it("shows the server's refusal inline", async () => {
  mockFetch({ "POST /api/v1/repos/o/r/leases/L1/break": { status: 403, body: { rule: "lease.break_denied", detail: "only Repository admins and the holder's Sponsor can break a Lease" } } });
  const onBroken = vi.fn();
  render(<BreakLeaseDialog owner="o" repo="r" lease={lease} onClose={() => {}} onBroken={onBroken} />);
  await userEvent.click(screen.getByRole("button", { name: "Break Lease" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("only Repository admins");
  expect(onBroken).not.toHaveBeenCalled();
});
