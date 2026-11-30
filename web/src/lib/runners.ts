/** One Runner as listed by GET …/runners. */
export interface RunnerJson {
  id: string; name: string; kind: "embedded" | "standalone"; scope: "site" | "owner" | "repo"; inherited?: boolean; executor: string; labels: string[];
  version: string; os: string; arch: string; max_concurrency: number; allow_shell: boolean; status: "online" | "offline" | "disabled" | "unavailable";
  status_detail?: string; disabled: boolean; current_jobs: { job_id: string; run_number: number; repo: string }[]; registered_at: string; last_seen_at?: string;
}
/** One registration token (never its secret) as listed by GET …/runners. */
export interface RegTokenJson { id: string; scope: string; status: "active" | "used" | "expired"; created_at: string; expires_at: string; used_at?: string; runner_id?: string }
/** POST …/runners/registration_tokens: the plaintext token is shown once. */
export interface NewRegToken { token: string; id: string; scope: string; expires_at: string; command: string }

/** "5 s ago", "3 min ago", "2 h ago", "4 d ago", or "never". */
export function ago(iso: string | undefined, now = Date.now()): string {
  if (!iso) return "never";
  const s = Math.max(0, Math.round((now - new Date(iso).getTime()) / 1000));
  if (s < 60) return `${s} s ago`;
  if (s < 3600) return `${Math.floor(s / 60)} min ago`;
  if (s < 86400) return `${Math.floor(s / 3600)} h ago`;
  return `${Math.floor(s / 86400)} d ago`;
}
