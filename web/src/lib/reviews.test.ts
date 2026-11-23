import { applicable, groupThreads, pendingCount, stateLabel, suggestionOf, threadsAt, type ReviewComment } from "./reviews";

const c = (id: string, over: Partial<ReviewComment> = {}): ReviewComment => ({
  id, review_id: "V1", author: { id: "U", slug: "mira", kind: "user" }, path: "a.go", side: "right", line: 3, commit_sha: "x", body: "hm",
  outdated: false, resolved: false, applied: false, pending: false, created_at: "2026-01-01T00:00:00Z", edited_at: null, ...over,
});

it("groups replies under their root", () => {
  const ts = groupThreads([c("1"), c("2", { parent_id: "1" }), c("3", { line: 9 })]);
  expect(ts.map((t) => [t.root.id, t.replies.length])).toEqual([["1", 1], ["3", 0]]);
});

it("finds threads at a line and hides outdated ones", () => {
  const ts = groupThreads([c("1"), c("2", { outdated: true }), c("3", { side: "left" })]);
  expect(threadsAt(ts, "a.go", "right", 3).map((t) => t.root.id)).toEqual(["1"]);
  expect(threadsAt(ts, "a.go", "left", 3)).toHaveLength(1);
});

it("extracts suggestions", () => {
  expect(suggestionOf("x\n```suggestion\na\n b\n```")).toEqual(["a", " b"]);
  expect(suggestionOf("```suggestion\n```")).toEqual([]);
  expect(suggestionOf("```go\nx\n```")).toBeNull();
  expect(suggestionOf("```suggestion\nunterminated")).toBeNull();
});

it("knows which suggestions can be applied", () => {
  const sug = "```suggestion\nx\n```";
  const [t] = groupThreads([c("1", { body: sug })]);
  expect(applicable(t)).toBe(true);
  for (const over of [{ pending: true }, { outdated: true }, { applied: true }, { resolved: true }, { side: "left" as const }])
    expect(applicable(groupThreads([c("1", { body: sug, ...over })])[0])).toBe(false);
});

it("labels states and counts pending comments", () => {
  expect(stateLabel("changes_requested")).toBe("Changes requested");
  expect(stateLabel("")).toBe("");
  expect(pendingCount([c("1", { pending: true }), c("2")])).toBe(1);
});
