/** Leases (SPEC §14.5): types, formatting and the REST path helpers shared by the Lease components. */

export interface Lease {
  id: string;
  repo_id: string;
  holder_id: string;
  holder: string;
  target_kind: "issue" | "branch" | "path";
  target: string;
  purpose?: string;
  acquired_at: string;
  expires_at: string;
  renew_count: number;
  released_at?: string;
  released_reason?: string;
}

/** `/repos/{owner}/{repo}/leases` (relative to /api/v1). */
export const leasesApi = (owner: string, repo: string) => `/repos/${owner}/${repo}/leases`;

/** Milliseconds until the Lease expires (negative once it has). */
export const msLeft = (l: Pick<Lease, "expires_at">, now: number) => Date.parse(l.expires_at) - now;

/** A Lease is active while it is unreleased and unexpired. */
export const isActive = (l: Lease, now: number) => !l.released_at && msLeft(l, now) > 0;

/** "18 m left", "42 s left", "2 h 5 m left" or "expired". */
export function formatLeft(ms: number): string {
  if (ms <= 0) return "expired";
  const s = Math.ceil(ms / 1000);
  if (s < 60) return `${s} s left`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m} m left`;
  const h = Math.floor(m / 60);
  return m % 60 ? `${h} h ${m % 60} m left` : `${h} h left`;
}

/** How a target reads: `#42` for an Issue, the branch name or the glob otherwise. */
export const targetLabel = (l: Pick<Lease, "target_kind" | "target">) => (l.target_kind === "issue" ? `#${l.target}` : l.target);

/** Human text for the reason a Lease ended. */
export const REASON_TEXT: Record<string, string> = {
  released: "released by its holder", expired: "expired", broken: "broken by an admin or Sponsor",
  issue_closed: "the Issue closed", pr_merged: "the Pull Request merged", pr_closed: "the Pull Request closed", holder_paused: "the holder was paused",
};
