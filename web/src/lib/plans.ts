/** Plan types and helpers (M23, SPEC §14.6). */
export interface PlanFile { path: string; change: "add" | "modify" | "delete" | "rename"; reason?: string }
export interface PlanDoc {
  summary: string;
  approach?: string;
  files: PlanFile[];
  tests?: { strategy?: string; commands?: string[] };
  risks?: string[];
  out_of_scope?: string[];
  estimated_changed_lines?: number;
}
export type PlanStatus = "proposed" | "approved" | "changes_requested" | "rejected" | "superseded";
export interface Plan {
  id: string;
  repo_id: string;
  number: number;
  revision: number;
  status: PlanStatus;
  author: string;
  doc: PlanDoc;
  decided_by?: string;
  decision_note?: string;
  auto_approved?: boolean;
  created_at: string;
  decided_at?: string;
}
export interface AwaitingPlan { plan: Plan; owner: string; repo: string; title: string }
export type PlanDecision = "approve" | "request_changes" | "reject";

export const plansApi = (owner: string, repo: string, n: number) => `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/issues/${n}/plans`;

/** Label of a Plan's status; policy auto-approvals read "approved by policy". */
export function statusLabel(p: Pick<Plan, "status" | "auto_approved" | "decided_by">): string {
  if (p.status === "approved") return p.auto_approved ? "Approved by policy" : `Approved by @${p.decided_by ?? "a User"}`;
  return { proposed: "Awaiting decision", changes_requested: "Changes requested", rejected: "Rejected", superseded: "Superseded" }[p.status];
}

export interface PlanDiff { added: string[]; removed: string[]; changed: string[]; summaryChanged: boolean; approachChanged: boolean; linesDelta: number }

/** What changed between two revisions of a Plan: files added/removed/changed (change kind or reason) and text fields. */
export function diffPlans(prev: PlanDoc, next: PlanDoc): PlanDiff {
  const a = new Map(prev.files.map((f) => [f.path, f]));
  const b = new Map(next.files.map((f) => [f.path, f]));
  return {
    added: [...b.keys()].filter((p) => !a.has(p)),
    removed: [...a.keys()].filter((p) => !b.has(p)),
    changed: [...b.keys()].filter((p) => a.has(p) && (a.get(p)!.change !== b.get(p)!.change || (a.get(p)!.reason ?? "") !== (b.get(p)!.reason ?? ""))),
    summaryChanged: prev.summary !== next.summary,
    approachChanged: (prev.approach ?? "") !== (next.approach ?? ""),
    linesDelta: (next.estimated_changed_lines ?? 0) - (prev.estimated_changed_lines ?? 0),
  };
}
