/** Issue shapes returned by /api/v1/repos/{owner}/{repo}/issues and /search/issues. */

export interface Person { id: string; slug: string; kind: string }
export interface IssueLabel { id: string; name: string; color: string; description: string; open_issues?: number }
export interface Milestone { id: string; title: string; description: string; due_on: string | null; state: "open" | "closed"; open_issues: number; closed_issues: number }
export interface Reaction { emoji: string; count: number; mine: boolean }

export interface PullConflict { path: string; kind: string; base?: string; ours?: string; theirs?: string }
/** The pull-request half of an Issue of kind "pr" (SPEC §5.2). */
export interface PullInfo {
  head_repo_id: string; head_ref: string; head_sha: string; base_ref: string; base_sha: string; merge_base: string; is_draft: boolean; check_state?: string;
  merged_at: string | null; merged_by: Person | null; merge_sha: string; merge_strategy: string; auto_merge?: boolean; auto_merge_strategy?: string;
  mergeable: "clean" | "conflict" | "unknown"; mergeable_reason?: string; conflicts: PullConflict[];
  /** Code review outcome: changes_requested, approved, review_requested or "". */
  review_decision?: "" | "approved" | "changes_requested" | "review_requested";
}

export interface Issue {
  id: string;
  owner?: string;
  repo?: string;
  number: number;
  kind: "issue" | "pr";
  title: string;
  body: string;
  body_html?: string;
  state: "open" | "closed";
  state_reason: string;
  author: Person;
  labels: IssueLabel[];
  assignees: Person[];
  milestone: Milestone | null;
  locked: boolean;
  lock_reason?: string;
  pinned?: boolean;
  comment_count: number;
  reactions?: Reaction[];
  created_at: string;
  updated_at: string;
  closed_at: string | null;
  pull?: PullInfo;
}

export interface IssueComment {
  id: string;
  author: Person;
  body: string;
  body_html?: string;
  kind: "comment" | "event";
  event?: string;
  reactions?: Reaction[];
  created_at: string;
  edited_at: string | null;
}

export interface IssueDoc extends Issue { comments: IssueComment[] }
export interface IssuePage { issues: Issue[]; open_count: number; closed_count: number; next_cursor: string }
export interface IssueTemplate { file: string; name: string; about: string; labels: string[]; assignees: string[]; body: string }

/** The eight reactions the server accepts (SPEC §9.2). */
export const REACTIONS = ["👍", "👎", "😄", "🎉", "😕", "❤️", "🚀", "👀"];

/** API base path of a Repository's Issues area. */
export const issuesApi = (owner: string, repo: string) => `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}`;

/** A timeline event as stored in a comment's `event` JSON. */
export interface TimelineEv { type: string; label?: string; assignee?: string; reason?: string; title?: string; commit?: string; sha?: string; strategy?: string; into?: string; from?: string; to?: string; ref?: string; state?: string; reviewer?: string; codeowner?: boolean; count?: number; holder?: string; expires_at?: string; note?: string; auto_approved?: boolean; revision?: number }

/** Parses a comment's event JSON; unknown or malformed input yields type "unknown". */
export function parseEvent(s?: string): TimelineEv {
  try { return { type: "unknown", ...(JSON.parse(s ?? "") as object) }; } catch { return { type: "unknown" }; }
}

/** Plain-text sentence for a timeline event (the actor is rendered separately). */
export function eventText(e: TimelineEv): string {
  switch (e.type) {
    case "labeled": return `added the ${e.label} label`;
    case "unlabeled": return `removed the ${e.label} label`;
    case "assigned": return `assigned ${e.assignee}`;
    case "unassigned": return `unassigned ${e.assignee}`;
    case "renamed": return `changed the title to “${e.title}”`;
    case "reopened": return "reopened this";
    case "closed": return e.commit ? `closed this in commit ${e.commit.slice(0, 7)}` : `closed this as ${(e.reason ?? "completed").replace("_", " ")}`;
    case "merged": return `merged this into ${e.into ?? "the base branch"} (${strategyLabel(e.strategy)}) as ${(e.sha ?? "").slice(0, 7)}`;
    case "head_updated": return `pushed new commits (${(e.to ?? "").slice(0, 7)})`;
    case "base_changed": return `changed the base branch from ${e.from} to ${e.to}`;
    case "ready_for_review": return "marked this as ready for review";
    case "converted_to_draft": return "converted this to a draft";
    case "head_deleted": return `deleted the ${e.ref} branch`;
    case "reviewed": return ({ approved: "approved these changes", changes_requested: "requested changes", commented: "reviewed these changes" } as Record<string, string>)[e.state ?? ""] ?? "reviewed";
    case "review_requested": return e.codeowner ? `was requested to review as a code owner: ${e.reviewer}` : `requested a review from ${e.reviewer}`;
    case "review_dismissed": return `dismissed ${e.reviewer}'s review${e.reason ? ` (${e.reason})` : ""}`;
    case "suggestions_applied": return `applied ${e.count} suggestion${e.count === 1 ? "" : "s"} in ${(e.sha ?? "").slice(0, 7)}`;
    case "locked": return e.reason ? `locked this conversation as ${e.reason}` : "locked this conversation";
    case "unlocked": return "unlocked this conversation";
    case "lease_claimed": return `claimed a Lease on this Issue until ${new Date(e.expires_at ?? "").toLocaleTimeString()}`;
    case "lease_released": return "released the Lease on this Issue";
    case "lease_expired": return `the Lease held by @${e.holder} expired`;
    case "lease_broken": return `broke the Lease held by @${e.holder}`;
    case "plan_proposed": return "proposed a Plan";
    case "plan_approved": return e.auto_approved ? "approved by policy" : "approved the Plan";
    case "plan_changes_requested": return `requested changes to the Plan${e.note ? `: ${e.note}` : ""}`;
    case "plan_rejected": return `rejected the Plan${e.note ? `: ${e.note}` : ""}`;
    case "transferred": return `transferred this Issue from ${e.from}`;
    default: return "updated this";
  }
}

/** Human name of a merge strategy id. */
export function strategyLabel(s?: string): string {
  return ({ merge: "merge commit", squash: "squash", rebase: "rebase", ff: "fast-forward" } as Record<string, string>)[s ?? ""] ?? (s || "merge");
}

const TOKEN = /\S+:"[^"]*"|"[^"]*"|\S+/g;
const tokens = (q: string): string[] => q.match(TOKEN) ?? [];

/** Adds `key:value` to a search query, or removes it when already present (values with spaces are quoted). */
export function toggleFilter(q: string, key: string, value: string): string {
  const tok = `${key}:${/\s/.test(value) ? `"${value}"` : value}`;
  const parts = tokens(q);
  const next = parts.includes(tok) ? parts.filter((p) => p !== tok) : [...parts, tok];
  return next.join(" ");
}

/** True when the query already contains `key:value`. */
export function hasFilter(q: string, key: string, value: string): boolean {
  return tokens(q).includes(`${key}:${/\s/.test(value) ? `"${value}"` : value}`);
}

/** Replaces the `is:open|closed` state token of a query. */
export function withState(q: string, state: "open" | "closed"): string {
  const parts = tokens(q).filter((p) => p !== "is:open" && p !== "is:closed");
  return [`is:${state}`, ...parts].join(" ");
}

/** Value of the first `key:value` token of a query ("" when absent); quotes are stripped. */
export function filterValue(q: string, key: string): string {
  const t = tokens(q).find((p) => p.startsWith(`${key}:`));
  return t ? t.slice(key.length + 1).replace(/^"|"$/g, "") : "";
}

/** Replaces every `key:` token of a query with `key:value` (or removes them when value is ""). */
export function setFilter(q: string, key: string, value: string): string {
  const parts = tokens(q).filter((p) => !p.startsWith(`${key}:`));
  if (value) parts.push(`${key}:${/\s/.test(value) ? `"${value}"` : value}`);
  return parts.join(" ");
}

/** Outcome of one item of a bulk update (PATCH /repos/{o}/{r}/issues). */
export interface BulkResult { number: number; ok: boolean; rule?: string; message?: string }
/** The change a bulk update applies. */
export interface BulkPatch { numbers: number[]; state?: "open" | "closed"; add_labels?: string[]; remove_labels?: string[]; assignees?: string[]; milestone?: string }
/** The viewer's relation to a thread (GET /issues/{n}/subscription). */
export interface Subscription { subscribed: boolean; participants: Person[] }
