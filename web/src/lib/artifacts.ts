/** One Artifact of a Run (GET /repos/{o}/{r}/runs/{n}/artifacts). */
export interface ArtifactJson {
  id: string; name: string; job_id: string; job_key: string; size: number; file_count: number; sha256: string;
  status: "available" | "expired"; expires_at?: string; created_at: string;
}
/** One cache outcome of a Job (GET /jobs/{id} → cache_results). */
export interface CacheResultJson { key: string; matched_key?: string; result: "hit" | "partial" | "miss" | "error" | "skipped"; size_bytes?: number }
/** One cache entry (GET /repos/{o}/{r}/caches). */
export interface CacheEntryJson { id: string; key: string; scope: string; size: number; created_at: string; last_used_at: string }

/** Human size: 1.5 MiB, 12 KiB, 7 B. */
export function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  const u = ["KiB", "MiB", "GiB", "TiB"];
  let v = n / 1024, i = 0;
  while (v >= 1024 && i < u.length - 1) { v /= 1024; i++; }
  return `${v >= 10 ? Math.round(v) : Math.round(v * 10) / 10} ${u[i]}`;
}
