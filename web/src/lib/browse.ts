/** Wire types of the code-browser API (internal/service/browse) and the path helpers shared by its screens. */

export interface Person { name: string; email: string; when: string }
export interface CommitRef { sha: string; subject: string; author: string; when: string }
export interface TreeEntry { name: string; type: "tree" | "blob" | "symlink" | "commit"; mode: string; sha: string; size?: number; commit?: CommitRef }
export interface Readme { path: string; html: string }
export interface AgentsCard { path: string; preview: string; lines: number }
export interface TreeDoc { ref: string; kind: string; sha: string; path: string; entries: TreeEntry[]; head?: CommitRef; readme?: Readme; agents?: AgentsCard }
export interface BlobDoc {
  ref: string; kind: "text" | "image" | "binary" | "toolarge"; sha: string; commit?: string; path: string; name: string; size: number; mode: string;
  lang?: string; plain?: boolean; line_count: number; lines?: string[]; markdown?: string; symlink?: string;
}
export interface Trailer { key: string; value: string }
export interface Edge { from: number; to: number }
export interface Graph { col: number; cols: number; edges: Edge[] }
export interface CommitDoc {
  sha: string; subject: string; body?: string; author: Person; committer: Person; parents: string[]; trailers?: Trailer[]; signed: boolean; verification?: "verified" | "unverified"; co_authors?: string[]; generated_by?: string; graph?: Graph; status?: "success" | "pending" | "failure";
}
export interface CommitsDoc { ref: string; items: CommitDoc[]; next_cursor?: string }
export interface DiffLine { kind: " " | "+" | "-"; old?: number; new?: number; text: string }
export interface Hunk { old_start: number; old_lines: number; new_start: number; new_lines: number; lines: DiffLine[] }
export interface FileDoc { path: string; old_path?: string; status: "A" | "M" | "D" | "R"; binary?: boolean; added: number; deleted: number; lazy?: boolean; hunks?: Hunk[] }
export interface CommitDetailDoc extends CommitDoc { files: FileDoc[] }
export interface CompareDoc { base: string; head: string; base_sha: string; head_sha: string; merge_base?: string; ahead: number; behind: number; commits: CommitDoc[]; files: FileDoc[]; mergeable?: "clean" | "conflicts" | "unknown"; contributors?: string[] }
export interface RefDoc { name: string; kind: "branch" | "tag"; sha: string; default?: boolean; commit?: CommitRef; ahead: number; behind: number; protected?: boolean; status?: string }
export interface BlameGroup { sha: string; subject: string; author: string; when: string; start: number; generated_by?: string; lines: string[] }
export interface BlameDoc { ref: string; sha: string; path: string; groups: BlameGroup[] }

/** `/api/v1/repos/{owner}/{name}` prefix. */
export const repoApi = (owner: string, repo: string) => `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}`;
/** Encode a `ref/path` tail segment by segment, keeping the slashes. */
export const encodePath = (p: string) => p.split("/").filter(Boolean).map(encodeURIComponent).join("/");
/** `/{owner}/{repo}` UI base. */
export const repoBase = (owner: string, repo: string) => `/${owner}/${repo}`;
/** Parent directory of a path ("" for a top-level entry). */
export const dirname = (p: string) => p.split("/").slice(0, -1).join("/");
/** Seven-character abbreviation of a SHA. */
export const short = (sha: string) => sha.slice(0, 7);
/** Human size: 612 B, 1.4 KB, 3.2 MB. */
export function humanSize(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / 1024 / 1024).toFixed(1)} MB`;
}
/** Relative age for a timestamp: "4 h ago", "3 d ago". */
export function ago(iso: string, now = Date.now()): string {
  const s = Math.max(0, Math.round((now - new Date(iso).getTime()) / 1000));
  if (s < 60) return "just now";
  const units: [number, string][] = [[60, "min"], [3600, "h"], [86400, "d"], [86400 * 30, "mo"], [86400 * 365, "y"]];
  let out = `${s} s`;
  let div = 1;
  for (const [u, l] of units) { if (s >= u) { div = u; out = `${Math.floor(s / div)} ${l}`; } }
  return `${out} ago`;
}
