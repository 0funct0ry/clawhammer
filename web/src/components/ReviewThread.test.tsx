import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { groupThreads, type ReviewComment } from "../lib/reviews";
import { ReviewThread } from "./ReviewThread";

const c = (id: string, over: Partial<ReviewComment> = {}): ReviewComment => ({
  id, review_id: "V1", author: { id: "U", slug: "mira", kind: "user" }, path: "a.go", side: "right", line: 3, commit_sha: "x", body: "plain",
  outdated: false, resolved: false, applied: false, pending: false, created_at: "2026-01-01T00:00:00Z", edited_at: null, ...over,
});
const handlers = () => ({ onReply: vi.fn(), onResolve: vi.fn(), onApply: vi.fn(), onToggleBatch: vi.fn(), onDelete: vi.fn() });
const show = (cs: ReviewComment[], h = handlers(), canApply = true, batch = false) => {
  render(<ReviewThread thread={groupThreads(cs)[0]} owner="o" repo="r" signedIn canApply={canApply} batch={batch} original={["old"]} {...h} />);
  return h;
};

it("renders a suggestion with apply and batch actions", async () => {
  const h = show([c("1", { body: "```suggestion\nnew\n```" })]);
  expect(screen.getByText("− old")).toBeInTheDocument();
  expect(screen.getByText("+ new")).toBeInTheDocument();
  await userEvent.click(screen.getByText("Apply suggestion"));
  expect(h.onApply).toHaveBeenCalled();
  await userEvent.click(screen.getByText("Add suggestion to batch"));
  expect(h.onToggleBatch).toHaveBeenCalled();
});

it("hides suggestion actions when outdated, and shows the badge", () => {
  show([c("1", { body: "```suggestion\nnew\n```", outdated: true })]);
  expect(screen.getByText("Outdated")).toBeInTheDocument();
  expect(screen.queryByText("Apply suggestion")).toBeNull();
});

it("resolves and replies", async () => {
  const h = show([c("1")]);
  await userEvent.click(screen.getByText("Resolve conversation"));
  expect(h.onResolve).toHaveBeenCalledWith(true);
  await userEvent.click(screen.getByText("Reply…"));
  await userEvent.type(screen.getByLabelText("Reply"), "ok");
  await userEvent.click(screen.getByText("Reply"));
  expect(h.onReply).toHaveBeenCalledWith("ok");
});

it("shows pending and resolved state", () => {
  show([c("1", { pending: true }), c("2", { parent_id: "1" })]);
  expect(screen.getAllByText("Pending")).toHaveLength(1);
  expect(screen.queryByText("Reply…")).toBeNull();
});
