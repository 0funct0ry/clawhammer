/** Types and small helpers for migrations and Mirrors (M18). */

export interface Mirror {
  id: string; repo_id: string; direction: "pull" | "push"; provider: string; url: string; username: string;
  enabled: boolean; status: "idle" | "syncing" | "failed"; interval: number;
  next_sync_at: string | null; last_sync_at: string | null; last_duration_ms: number; consecutive_failures: number; last_error: string;
  last_result: { added?: number; updated?: number; deleted?: number; rejected?: number; refs?: string[]; rejects?: string[] } | null;
  sync_on_push: boolean; prune: boolean; credential_set: boolean; public_key: string; ssh_host_key: string; repo?: string;
}

export interface Migration {
  id: string; repo_id: string; provider: string; source_url: string; source_owner: string; source_name: string;
  items: string[] | null; as_mirror: boolean; interval: number; visibility: string;
  status: "queued" | "running" | "completed" | "failed" | "cancelled"; phase: string;
  progress: Record<string, { done: number; total: number }> | null; warnings: string[] | null; warning_count: number;
  error: string; token_login: string; has_credential: boolean; created_at: string; started_at: string | null; finished_at: string | null;
  repo?: { owner: string; name: string };
}

export interface MigrationPreview {
  name: string; description: string; default_branch: string; private: boolean; size_kb: number; web_url: string; token_login: string; warnings: string[];
  counts: { labels: number; milestones: number; issues: number; pull_requests: number; releases: number };
}

export const PROVIDERS = [
  { id: "github", label: "GitHub" }, { id: "gitea", label: "Gitea" }, { id: "forgejo", label: "Forgejo" }, { id: "git", label: "Plain Git URL" },
] as const;

export const ITEM_CHOICES = [
  { id: "labels", label: "Labels" }, { id: "milestones", label: "Milestones" }, { id: "issues", label: "Issues" }, { id: "pulls", label: "Pull Requests" },
  { id: "comments", label: "Comments" }, { id: "reviews", label: "Reviews" }, { id: "releases", label: "Releases" },
] as const;

/** Sync intervals offered in the Mirror dialogs (seconds; 0 = manual or push-driven only). */
export const INTERVALS = [
  { label: "Every 10 minutes", seconds: 600 }, { label: "Every hour", seconds: 3600 }, { label: "Every 8 hours", seconds: 28800 },
  { label: "Every day", seconds: 86400 }, { label: "Manual only", seconds: 0 },
] as const;

export const intervalLabel = (s: number) => INTERVALS.find((i) => i.seconds === s)?.label ?? `Every ${s} s`;

/** Parses "remote=local" lines into an author map; returns the first bad line as `error`. */
export function parseAuthorMap(text: string): { map: Record<string, string>; error?: string } {
  const map: Record<string, string> = {};
  for (const raw of text.split("\n")) {
    const line = raw.trim();
    if (!line) continue;
    const [k, v, ...rest] = line.split("=").map((s) => s.trim());
    if (!k || !v || rest.length) return { map, error: `"${line}" must be written remote=local` };
    map[k] = v;
  }
  return { map };
}

export const migrationDone = (m: Pick<Migration, "status">) => m.status === "completed" || m.status === "failed" || m.status === "cancelled";
