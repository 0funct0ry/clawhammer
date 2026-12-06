import type { Plan } from "../lib/plans";

/** Plan revisions shared by the component tests. */
export const plan1: Plan = { id: "p1", repo_id: "r", number: 42, revision: 1, status: "changes_requested", author: "scout", created_at: "2026-01-01T00:00:00Z", decided_by: "daniel", decision_note: "drop extra.go",
  doc: { summary: "Fix retry", approach: "off by one", files: [{ path: "a.go", change: "modify", reason: "fix" }, { path: "extra.go", change: "add" }], estimated_changed_lines: 40 } };
export const plan2: Plan = { id: "p2", repo_id: "r", number: 42, revision: 2, status: "proposed", author: "scout", created_at: "2026-01-01T01:00:00Z",
  doc: { summary: "Fix retry (narrowed)", approach: "off by one", files: [{ path: "a.go", change: "modify", reason: "fix loop bound" }], tests: { strategy: "table tests", commands: ["go test ./..."] }, risks: ["callers"], estimated_changed_lines: 12 } };
