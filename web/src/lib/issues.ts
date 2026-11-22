/** Issue shapes returned by /api/v1/repos/{owner}/{repo}/issues and /search/issues. */

export interface Person { id: string; slug: string; kind: string }
export interface IssueLabel { id: string; name: string; color: string; description: string }
export interface Milestone { id: string; title: string; description: string; due_on: string | null; state: "open" | "closed"; open_issues: number; closed_issues: number }
export interface Reaction { emoji: string; count: number; mine: boolean }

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
  comment_count: number;
  reactions?: Reaction[];
  created_at: string;
  updated_at: string;
  closed_at: string | null;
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
export interface TimelineEv { type: string; label?: string; assignee?: string; reason?: string; title?: string; commit?: string }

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
    default: return "updated this";
  }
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
