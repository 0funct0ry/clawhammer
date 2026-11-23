import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { pull, status } from "../screens/pulls.fixtures";
import { MergeBox, mergeCommands } from "./MergeBox";

const base = "/repos/bob/atlas-api/pulls/1";

it("merges with the chosen strategy and the expected head", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/bob/atlas-api/pulls/1/merge": { body: {} } });
  const done = vi.fn();
  render(<MergeBox base={base} issue={pull(1)} status={status()} signedIn onMerged={done} onReady={() => {}} />);
  await userEvent.click(screen.getByRole("button", { name: "Merge strategy" }));
  await userEvent.click(screen.getByRole("menuitem", { name: /Squash and merge/ }));
  expect(screen.getByText(/git merge --squash/)).toBeInTheDocument();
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

it("arms and cancels merge-when-checks-pass", async () => {
  const calls = mockFetch({ "PUT /api/v1/repos/bob/atlas-api/pulls/1/auto-merge": { body: {} }, "DELETE /api/v1/repos/bob/atlas-api/pulls/1/auto-merge": { body: {} } });
  const done = vi.fn();
  const { rerender } = render(<MergeBox base={base} issue={pull(1)} status={status()} signedIn onMerged={done} onReady={() => {}} />);
  await userEvent.click(screen.getByLabelText("Merge when checks pass"));
  await waitFor(() => expect(done).toHaveBeenCalled());
  expect(JSON.parse(String(calls[0].init?.body))).toEqual({ strategy: "merge" });
  rerender(<MergeBox base={base} issue={pull(1, {}, { auto_merge: true, auto_merge_strategy: "merge" })} status={status()} signedIn onMerged={done} onReady={() => {}} />);
  expect(screen.getByLabelText("Merge when checks pass")).toBeChecked();
  await userEvent.click(screen.getByLabelText("Merge when checks pass"));
  await waitFor(() => expect(calls.map((c) => c.key)).toContain("DELETE /api/v1/repos/bob/atlas-api/pulls/1/auto-merge"));
});

it("sends the delete-branch choice and shows command line instructions per strategy", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/bob/atlas-api/pulls/1/merge": { body: {} } });
  render(<MergeBox base={base} issue={pull(1)} status={status()} signedIn onMerged={() => {}} onReady={() => {}} owner="bob" repo="atlas-api" />);
  expect(screen.getByText("View command line instructions")).toBeInTheDocument();
  await userEvent.click(screen.getByLabelText("Delete branch after merge"));
  await userEvent.click(screen.getByRole("button", { name: "Create a merge commit" }));
  await waitFor(() => expect(calls.length).toBe(1));
  expect(JSON.parse(String(calls[0].init?.body)).delete_branch).toBe(true);
  expect(mergeCommands("u", "main", "feat", "ff")).toContain("git merge --ff-only feat");
  expect(mergeCommands("u", "main", "feat", "rebase")).toContain("git rebase main feat");
});
