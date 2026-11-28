import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { CommitDialog } from "./CommitDialog";

const props = { open: true, branch: "main", suggestedBranch: "daniel-patch-1", defaultMessage: "Update a.go", onClose: () => {} };

it("commits directly by default and sends the form", async () => {
  const onSubmit = vi.fn().mockResolvedValue(undefined);
  render(<CommitDialog {...props} onSubmit={onSubmit} />);
  await userEvent.click(screen.getByRole("checkbox", { name: /Signed-off-by/ }));
  await userEvent.click(screen.getByRole("button", { name: "Commit changes" }));
  await waitFor(() => expect(onSubmit).toHaveBeenCalledWith({ message: "Update a.go", branch: "main", new_branch: undefined, signoff: true }));
});

it("disables direct commit on a protected branch and offers a new branch with the suggested name", async () => {
  const onSubmit = vi.fn().mockResolvedValue(undefined);
  render(<CommitDialog {...props} preview={{ direct_allowed: false, rule: "protection.require_pr", reason: "blocked", can_write: true, archived: false }} onSubmit={onSubmit} />);
  expect(screen.getByText(/main is protected: this will be refused with protection.require_pr/)).toBeInTheDocument();
  expect(screen.getByRole("textbox", { name: "New branch name" })).toHaveValue("daniel-patch-1");
  await userEvent.click(screen.getByRole("button", { name: "Commit changes" }));
  await waitFor(() => expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ new_branch: "daniel-patch-1" })));
});

it("shows a failure from onSubmit in the dialog", async () => {
  render(<CommitDialog {...props} onSubmit={() => Promise.reject(new Error("changed while editing"))} />);
  await userEvent.click(screen.getByRole("button", { name: "Commit changes" }));
  expect(await screen.findByText("changed while editing")).toBeInTheDocument();
});
