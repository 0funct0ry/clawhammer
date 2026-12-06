import { act, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { LeaseChip } from "./LeaseChip";
import type { Lease } from "../lib/leases";

const lease: Lease = { id: "1", repo_id: "r", holder_id: "h", holder: "scout", target_kind: "issue", target: "42", acquired_at: "", expires_at: "2026-01-01T00:18:00Z", renew_count: 0 };

beforeEach(() => { vi.useFakeTimers(); vi.setSystemTime(new Date("2026-01-01T00:00:00Z")); });
afterEach(() => vi.useRealTimers());

it("counts down live and ends as expired", () => {
  render(<LeaseChip lease={lease} showTarget />);
  expect(screen.getByText(/leased by @scout, 18 m left/)).toBeInTheDocument();
  expect(screen.getByText("#42")).toBeInTheDocument();
  act(() => { vi.advanceTimersByTime(17 * 60_000 + 30_000); });
  expect(screen.getByText(/leased by @scout, 30 s left/)).toBeInTheDocument();
  act(() => { vi.advanceTimersByTime(31_000); });
  expect(screen.getByText(/leased by @scout, expired/)).toBeInTheDocument();
});
