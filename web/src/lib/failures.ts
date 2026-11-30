/** Wire types of the failure bundle (`clawhammer.failures/v1`) and helpers shared by the Failures UI. */
export interface LogRef { job_id: string; attempt?: number; lines?: number[] }
export interface FailureEntry {
  tool: string; severity: "error" | "warning" | "note"; kind: string; test?: string; path?: string; line?: number; col?: number; end_line?: number;
  rule?: string; message: string; excerpt?: string; step?: number; occurrences?: number; fingerprint: string; first_seen_run?: number; log_ref?: LogRef;
}
export interface FailureSummary { failed: number; errors: number; warnings: number; notes: number; truncated: number }
export interface FailureJob {
  key: string; matrix?: Record<string, string>; job_id: string; conclusion: string; exit_code: number | null;
  step?: { index: number; name: string }; summary: FailureSummary; failures: FailureEntry[]; log_ref?: LogRef;
}
export interface RunBundle { schema: string; run: { id: string; number: number; sha: string; ref: string }; partial?: boolean; jobs: FailureJob[]; summary: FailureSummary; next?: string }
export interface FlatFailure extends FailureEntry { jobKey: string; jobId: string; matrix?: Record<string, string> }
export interface FileGroup { path: string; items: FlatFailure[]; errors: number }

/** Every finding of the bundle with its Job. */
export function flatten(b: RunBundle): FlatFailure[] {
  return b.jobs.flatMap((j) => j.failures.map((f) => ({ ...f, jobKey: j.key, jobId: j.job_id, matrix: j.matrix })));
}

/** Groups by file, files with most errors first then by path; findings without a path go last under "". */
export function groupByFile(fs: FlatFailure[]): FileGroup[] {
  const m = new Map<string, FlatFailure[]>();
  for (const f of fs) { const k = f.path ?? ""; const a = m.get(k); if (a) a.push(f); else m.set(k, [f]); }
  const groups = [...m].map(([path, items]) => ({ path, items, errors: items.filter((i) => i.severity === "error").length }));
  return groups.sort((a, b) => (a.path === "" ? 1 : b.path === "" ? -1 : b.errors - a.errors || a.path.localeCompare(b.path)));
}

/** The `#L…` hash of a finding's log range, or "". */
export function logHash(f: { log_ref?: LogRef }): string {
  const l = f.log_ref?.lines;
  if (!l || l.length < 2 || l[0] <= 0) return "";
  return l[0] === l[1] ? `#L${l[0]}` : `#L${l[0]}-L${l[1]}`;
}

/** Sorted, de-duplicated log ranges of one Job's findings (used by `n` / `p` in the log). */
export function failureRanges(fs: { log_ref?: LogRef }[]): [number, number][] {
  const seen = new Set<string>();
  const out: [number, number][] = [];
  for (const f of fs) {
    const l = f.log_ref?.lines;
    if (!l || l.length < 2 || l[0] <= 0 || seen.has(`${l[0]}-${l[1]}`)) continue;
    seen.add(`${l[0]}-${l[1]}`);
    out.push([l[0], l[1]]);
  }
  return out.sort((a, b) => a[0] - b[0] || a[1] - b[1]);
}

/** True when the finding first appeared in this Run. */
export const isNew = (f: { first_seen_run?: number }, runNumber: number) => f.first_seen_run === undefined || f.first_seen_run === 0 || f.first_seen_run === runNumber;

/** Code-browser link of a finding's file at the Run's commit. */
export const fileLink = (owner: string, repo: string, sha: string, f: { path?: string; line?: number }) => f.path ? `/${owner}/${repo}/blob/${sha}/${f.path}${f.line ? `#L${f.line}` : ""}` : "";

/** A finding on a PR page: the bundle entry plus the Run and Job it came from. */
export interface PrFailure extends FailureEntry { runNumber: number; pipeline: string; jobId: string; jobKey: string }
/** Response of `GET …/pulls/{n}/failures`. */
export interface PullFailuresDoc { sha: string; runs: { pipeline: string; number: number; sha: string; status: string; failures: FailureEntry[]; jobs: Record<string, string> }[] }

/** Flattens the PR failures response; a finding's Job is the one named by its `log_ref`. */
export function prFailures(d: PullFailuresDoc): PrFailure[] {
  return d.runs.flatMap((r) => r.failures.map((f) => ({ ...f, runNumber: r.number, pipeline: r.pipeline, jobId: f.log_ref?.job_id ?? "", jobKey: r.jobs[f.log_ref?.job_id ?? ""] ?? "" })));
}

export const MAX_ANNOTATIONS_PER_FILE = 50;

/**
 * Splits one file's findings into those on new-side lines shown in the diff (keyed by line) and the rest
 * ("outside the changed lines"). `shown` is the set of new-side line numbers in the displayed hunks.
 * At most MAX_ANNOTATIONS_PER_FILE are placed inline; the overflow is counted in `hidden` (nothing is dropped silently).
 */
export function placeAnnotations(entries: PrFailure[], shown: ReadonlySet<number>): { byLine: Map<number, PrFailure[]>; outside: PrFailure[]; hidden: number } {
  const byLine = new Map<number, PrFailure[]>();
  const outside: PrFailure[] = [];
  let placed = 0, hidden = 0;
  for (const f of entries) {
    if (f.line && shown.has(f.line)) {
      if (placed >= MAX_ANNOTATIONS_PER_FILE) { hidden++; continue; }
      placed++;
      const a = byLine.get(f.line);
      if (a) a.push(f); else byLine.set(f.line, [f]);
    } else outside.push(f);
  }
  return { byLine, outside, hidden };
}
