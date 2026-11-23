/** Code review shapes and helpers (SPEC §9.3) for the endpoints under /pulls/{n}/reviews and /review-comments. */
import type { Person } from "./issues";

export type ReviewState = "pending" | "commented" | "approved" | "changes_requested" | "dismissed";
/** Overall review outcome shown on lists and the PR header; "" when nobody has been asked. */
export type ReviewDecision = "" | "approved" | "changes_requested" | "review_requested";

export interface Review {
  id: string; author: Person; state: ReviewState; body: string; body_html?: string; commit_sha: string;
  created_at: string; submitted_at: string | null; dismissed_at?: string | null; dismiss_reason?: string;
}
export interface ReviewComment {
  id: string; review_id: string; author: Person; parent_id?: string; path: string; side: "left" | "right"; line: number; start_line?: number;
  commit_sha: string; body: string; body_html?: string; outdated: boolean; resolved: boolean; applied: boolean; pending: boolean;
  created_at: string; edited_at: string | null;
}
export interface ReviewRequest { reviewer: Person; source: "manual" | "codeowners"; requested_at: string }
export interface Verdict { reviewer: Person; state: ReviewState }
export interface OwnedFile { path: string; owners: string[] }
export interface ReviewOverview {
  reviews: Review[]; comments: ReviewComment[]; requests: ReviewRequest[]; verdicts: Verdict[]; decision: ReviewDecision; owners: OwnedFile[];
}

/** A root comment and its replies. */
export interface Thread { root: ReviewComment; replies: ReviewComment[] }

/** Groups comments into threads (root first, replies in order). */
export function groupThreads(cs: ReviewComment[]): Thread[] {
  const roots = cs.filter((c) => !c.parent_id);
  return roots.map((root) => ({ root, replies: cs.filter((c) => c.parent_id === root.id) }));
}

/** Threads anchored at the last line of a range on one side of a file, ignoring outdated ones. */
export function threadsAt(ts: Thread[], path: string, side: "left" | "right", line: number): Thread[] {
  return ts.filter((t) => !t.root.outdated && t.root.path === path && t.root.side === side && t.root.line === line);
}

/** Replacement lines of the first ```suggestion fence in a comment body, or null. */
export function suggestionOf(body: string): string[] | null {
  const lines = body.replace(/\r\n/g, "\n").split("\n");
  const start = lines.findIndex((l) => l.trim() === "```suggestion");
  if (start < 0) return null;
  const out: string[] = [];
  for (const l of lines.slice(start + 1)) {
    if (l.trim() === "```") return out;
    out.push(l);
  }
  return null;
}

/** Label of a review state. */
export function stateLabel(s: ReviewState | ReviewDecision): string {
  return ({
    approved: "Approved", changes_requested: "Changes requested", commented: "Commented", dismissed: "Dismissed", pending: "Pending",
    review_requested: "Review requested", "": "",
  } as Record<string, string>)[s] ?? s;
}

/** Number of the viewer's pending (unsubmitted) comments. */
export const pendingCount = (cs: ReviewComment[]): number => cs.filter((c) => c.pending).length;

/** Applicable suggestions: open, current, not yet applied and submitted. */
export const applicable = (t: Thread): boolean => !t.root.pending && !t.root.outdated && !t.root.applied && !t.root.resolved && t.root.side === "right" && suggestionOf(t.root.body) !== null;
