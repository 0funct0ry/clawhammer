import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { RevokeTokenDialog } from "./RevokeTokenDialog";

const t = { id: "1", name: "laptop", prefix: "cwh_pat_ab12", scopes: [], repo_ids: null, expires_at: null, last_used_at: null, created_at: "" };

it("confirms before revoking", async () => {
  const onConfirm = vi.fn();
  render(<RevokeTokenDialog token={t} onClose={() => {}} onConfirm={onConfirm} />);
  expect(screen.getByText("laptop")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Revoke token" }));
  expect(onConfirm).toHaveBeenCalledWith(t);
});

it("is closed without a token", () => {
  render(<RevokeTokenDialog token={null} onClose={() => {}} onConfirm={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
});
