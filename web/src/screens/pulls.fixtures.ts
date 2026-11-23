import type { Issue, IssueDoc, PullInfo } from "../lib/issues";
import type { PullStatus } from "../lib/pulls";
import { issue } from "./issues.fixtures";

export const pullInfo = (over: Partial<PullInfo> = {}): PullInfo => ({
  head_repo_id: "R1", head_ref: "feat", head_sha: "aaaaaaa1", base_ref: "main", base_sha: "bbbbbbb2", merge_base: "ccccccc3", is_draft: false,
  merged_at: null, merged_by: null, merge_sha: "", merge_strategy: "", mergeable: "clean", conflicts: [], ...over,
});

export const pull = (n: number, over: Partial<Issue> = {}, p: Partial<PullInfo> = {}): Issue => ({ ...issue(n, { kind: "pr", title: `Pull ${n}` }), pull: pullInfo(p), ...over });

export const pullDoc = (n = 1, over: Partial<Issue> = {}, p: Partial<PullInfo> = {}): IssueDoc => ({
  ...pull(n, { title: "Add retry", ...over }, p),
  comments: [
    { id: "C1", author: { id: "U1", slug: "bob", kind: "user" }, body: "looks good", body_html: "<p>looks good</p>", kind: "comment", created_at: "2026-01-01T01:00:00Z", edited_at: null },
    { id: "E1", author: { id: "U1", slug: "bob", kind: "user" }, body: "", kind: "event", event: '{"type":"head_updated","to":"abcdef1234"}', created_at: "2026-01-01T02:00:00Z", edited_at: null },
  ],
});

export const status = (over: Partial<PullStatus> = {}): PullStatus => ({
  mergeable: "clean", conflicts: [], strategies: ["merge", "squash", "rebase", "ff"], can_merge: true, behind: 0,
  settings: { merge_strategies: ["merge", "squash", "rebase", "ff"], delete_branch_on_merge: false },
  requirements: [
    { code: "pull.open", met: true, text: "Pull Request is open" }, { code: "pull.not_draft", met: true, text: "Not a draft" },
    { code: "pull.mergeable", met: true, text: "No conflicts with the base branch" }, { code: "pull.write_access", met: true, text: "You have write access" },
  ], ...over,
});

export const compareDoc = {
  base: "main", head: "feat", base_sha: "bbbbbbb2", head_sha: "aaaaaaa1", merge_base: "ccccccc3", ahead: 1, behind: 0,
  commits: [{ sha: "aaaaaaa1111", subject: "add retry", author: { name: "Bob", email: "b@x", when: "2026-01-01T00:00:00Z" }, committer: { name: "Bob", email: "b@x", when: "2026-01-01T00:00:00Z" }, parents: ["c"], signed: false }],
  files: [{ path: "retry.go", status: "A", added: 3, deleted: 0, hunks: [{ old_start: 0, old_lines: 0, new_start: 1, new_lines: 3, lines: [{ kind: "+", new: 1, text: "package x" }] }] }],
};
