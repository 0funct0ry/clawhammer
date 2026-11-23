import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { pull, status } from "../screens/pulls.fixtures";
import { MergeBox } from "./MergeBox";

const base = "/repos/bob/atlas-api/pulls/1";

it("merges with the chosen strategy and the expected head", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/bob/atlas-api/pulls/1/merge": { body: {} } });
  const done = vi.fn();
  render(<MergeBox base={base} issue={pull(1)} status={status()} signedIn onMerged={done} onReady={() => {}} />);
  await userEvent.click(screen.getByRole("button", { name: "Merge strategy" }));
  await userEvent.click(screen.getByRole("menuitem", { name: /Squash and merge/ }));
  await userEvent.click(screen.getByRole("button", { name: "Squash and merge" }));
  await waitFor(() => expect(done).toHaveBeenCalled());
  const body = JSON.parse(String(calls[0].init?.body));
  expect(body).toMatchObject({ strategy: "squash", expected_head: "aaaaaaa1" });
});

it("disables merging and lists conflicting files", () => {
  const conflict = status({ can_merge: false, mergeable: "conflict", conflicts: [{ path: "a.txt", kind: "content" }],
    requirements: [{ code: "pull.mergeable", met: false, text: "1 conflicting file(s) must be resolved" }] });
  render(<MergeBox base={base} issue={pull(1)} status={conflict} signedIn onMerged={() => {}} onReady={() => {}} />);
  expect(screen.getByRole("button", { name: "Create a merge commit" })).toBeDisabled();
  expect(screen.getByRole("list", { name: "Conflicting files" })).toHaveTextContent("a.txt");
});

it("offers Ready for review on drafts and only enabled strategies", async () => {
  const ready = vi.fn();
  render(<MergeBox base={base} issue={pull(1, {}, { is_draft: true })} status={status({ strategies: ["rebase"] })} signedIn onMerged={() => {}} onReady={ready} />);
  await userEvent.click(screen.getByRole("button", { name: "Ready for review" }));
  expect(ready).toHaveBeenCalled();
  expect(screen.getByRole("button", { name: "Rebase and merge" })).toBeInTheDocument();
});

it("summarises merged and closed pull requests and hides actions for visitors", () => {
  const { rerender } = render(<MergeBox base={base} issue={pull(1, { state: "closed" }, { merged_at: "2026-01-02T00:00:00Z", merge_sha: "1234567890", merge_strategy: "squash" })} status={status()} signedIn onMerged={() => {}} onReady={() => {}} />);
  expect(screen.getByText(/Merged into/)).toBeInTheDocument();
  rerender(<MergeBox base={base} issue={pull(1, { state: "closed" })} status={status()} signedIn onMerged={() => {}} onReady={() => {}} />);
  expect(screen.getByText(/is closed/)).toBeInTheDocument();
  rerender(<MergeBox base={base} issue={pull(1)} status={status()} signedIn={false} onMerged={() => {}} onReady={() => {}} />);
  expect(screen.getByText("Sign in to merge.")).toBeInTheDocument();
});
