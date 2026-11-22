import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { RemoveSshKeyDialog } from "./RemoveSshKeyDialog";

const k = { id: "1", title: "laptop", fingerprint: "SHA256:abc", public_key: "", key_type: "ssh-ed25519", read_only: false, last_used_at: null, created_at: "" };

it("confirms before removing", async () => {
  const onConfirm = vi.fn();
  render(<RemoveSshKeyDialog sshKey={k} onClose={() => {}} onConfirm={onConfirm} />);
  expect(screen.getByText("laptop")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Remove key" }));
  expect(onConfirm).toHaveBeenCalledWith(k);
});

it("is closed without a key", () => {
  render(<RemoveSshKeyDialog sshKey={null} onClose={() => {}} onConfirm={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
});
