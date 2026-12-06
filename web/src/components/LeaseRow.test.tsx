import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { LeaseRow } from "./LeaseRow";
import type { Lease } from "../lib/leases";

const base: Lease = { id: "L1", repo_id: "r", holder_id: "h", holder: "scout", target_kind: "path", target: "src/**", purpose: "refactor", acquired_at: "", expires_at: "2099-01-01T00:00:00Z", renew_count: 0 };
const wrap = (row: React.ReactNode) => <table><tbody>{row}</tbody></table>;

it("shows an active Lease with a Break button", async () => {
  const onBreak = vi.fn();
  render(wrap(<LeaseRow lease={base} onBreak={onBreak} />));
  expect(screen.getByText("src/**")).toBeInTheDocument();
  expect(screen.getByText(/leased by @scout/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Break" }));
  expect(onBreak).toHaveBeenCalledWith(base);
});

it("explains why an ended Lease ended and offers no Break", () => {
  render(wrap(<LeaseRow lease={{ ...base, released_at: "2026-01-01T00:00:00Z", released_reason: "pr_merged" }} onBreak={() => {}} />));
  expect(screen.getByText(/the Pull Request merged/)).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Break" })).toBeNull();
});
