/** Pull Request helpers and shapes (SPEC §9.3), layered on the Issue shapes in `issues.ts`. */
import type { Issue, IssueDoc, PullConflict } from "./issues";

/** The merge box document from GET /pulls/{n}/status. */
export interface PullRequirement { code: string; met: boolean; text: string; link?: string }
export interface PullStatus {
  mergeable: "clean" | "conflict" | "unknown"; reason?: string; conflicts: PullConflict[]; strategies: string[];
  can_merge: boolean; requirements: PullRequirement[]; settings: { merge_strategies: string[]; delete_branch_on_merge: boolean }; behind: number;
}
export type PullDoc = IssueDoc;
export type PullState = "open" | "draft" | "merged" | "closed";

/** Display state of a Pull Request. */
export function pullState(i: Pick<Issue, "state" | "pull">): PullState {
  if (i.pull?.merged_at) return "merged";
  if (i.state === "closed") return "closed";
  return i.pull?.is_draft ? "draft" : "open";
}

/** `/{owner}/{repo}/pulls/{n}` UI path. */
export const pullPath = (owner: string, repo: string, n: number, tab = "") => `/${owner}/${repo}/pulls/${n}${tab ? `/${tab}` : ""}`;

/** Merge strategies in menu order with their button labels. */
export const STRATEGIES: { id: string; label: string; hint: string }[] = [
  { id: "merge", label: "Create a merge commit", hint: "All commits are kept and joined by a merge commit." },
  { id: "squash", label: "Squash and merge", hint: "The changes land as one commit on the base branch." },
  { id: "rebase", label: "Rebase and merge", hint: "Each commit is replayed onto the base branch." },
  { id: "ff", label: "Fast-forward only", hint: "Moves the base branch to the head; only possible without new base commits." },
];

/** Plain-language reason of a conflict kind. */
export function conflictText(kind: string): string {
  return ({
    content: "changed on both sides", add_add: "added on both sides", delete_modify: "deleted on one side, changed on the other",
    rename_rename: "renamed differently on both sides", rename_delete: "renamed on one side, deleted on the other", mode: "file mode changed on both sides", binary: "binary file changed on both sides",
  } as Record<string, string>)[kind] ?? kind;
}
