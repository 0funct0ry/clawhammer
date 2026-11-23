import { conflictText, pullPath, pullState, STRATEGIES } from "./pulls";

const pr = (over = {}) => ({ state: "open" as const, pull: { is_draft: false, merged_at: null } as never, ...over });

it("derives the display state", () => {
  expect(pullState(pr())).toBe("open");
  expect(pullState(pr({ pull: { is_draft: true, merged_at: null } }))).toBe("draft");
  expect(pullState(pr({ state: "closed" }))).toBe("closed");
  expect(pullState(pr({ state: "closed", pull: { is_draft: false, merged_at: "2026-01-01T00:00:00Z" } }))).toBe("merged");
});

it("builds paths and describes conflicts", () => {
  expect(pullPath("bob", "atlas-api", 3, "files")).toBe("/bob/atlas-api/pulls/3/files");
  expect(pullPath("bob", "atlas-api", 3)).toBe("/bob/atlas-api/pulls/3");
  expect(conflictText("delete_modify")).toMatch(/deleted/);
  expect(conflictText("zzz")).toBe("zzz");
  expect(STRATEGIES.map((s) => s.id)).toEqual(["merge", "squash", "rebase", "ff"]);
});
