import type { Issue, IssueDoc, IssueLabel } from "../lib/issues";

export const bug: IssueLabel = { id: "L1", name: "bug", color: "d73a4a", description: "" };
export const help: IssueLabel = { id: "L2", name: "help wanted", color: "008672", description: "" };
const person = { id: "U1", slug: "bob", kind: "user" };

export const issue = (n: number, over: Partial<Issue> = {}): Issue => ({
  id: `I${n}`, owner: "bob", repo: "atlas-api", number: n, kind: "issue", title: `Issue ${n}`, body: "body", body_html: "<p>body</p>", state: "open", state_reason: "",
  author: person, labels: [bug], assignees: [], milestone: null, locked: false, comment_count: 2, created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z", closed_at: null, ...over,
});

export const page = (issues: Issue[], over = {}) => ({ issues, open_count: issues.length, closed_count: 3, next_cursor: "", ...over });

export const doc = (n = 1): IssueDoc => ({
  ...issue(n, { title: "Retry is flaky", reactions: [{ emoji: "🎉", count: 1, mine: false }] }),
  comments: [
    { id: "C1", author: person, body: "on it", body_html: "<p>on it</p>", kind: "comment", created_at: "2026-01-01T01:00:00Z", edited_at: null },
    { id: "E1", author: person, body: "", kind: "event", event: '{"type":"labeled","label":"bug"}', created_at: "2026-01-01T02:00:00Z", edited_at: null },
  ],
});
