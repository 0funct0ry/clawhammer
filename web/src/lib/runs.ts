import type { StepInfo } from "./logRows";

export interface StepJson extends StepInfo { started_at?: string; finished_at?: string }
export interface JobJson {
  id: string; key: string; instance_id: string; name: string; check: string; attempt: number; status: string; conclusion: string; reason?: string;
  needs?: string; matrix?: string; hint?: string; started_at?: string; finished_at?: string; steps?: StepJson[];
}
export interface RunJson {
  id: string; number: number; pipeline: string; pipeline_name: string; title: string; trigger: string; ref: string; sha: string; status: string; conclusion: string;
  approval: string; reason?: string; queued_reason?: string; rerun_of_run_id?: string; created_at: string; started_at?: string; completed_at?: string; jobs?: JobJson[];
  owner?: string; repo?: string; actor_id?: string; source?: string; pipeline_path?: string; pipeline_format?: "yaml" | "toml"; runner_notice?: string; can_write?: boolean;
}
/** GET /runs and GET /repos/{o}/{r}/runs. */
export interface RunsPage { runs: RunJson[]; next?: string; runner_notice?: string; can_write?: boolean }
export interface JobDetail { job: JobJson; run_number: number; attempt: number; log_lines: number; log_truncated: boolean; logs_expired: boolean; cache_results?: import("./artifacts").CacheResultJson[] }

/** One combined label for a Run or Job: its conclusion once completed, else its status. */
export const stateLabel = (status: string, conclusion: string) => (status === "completed" && conclusion ? conclusion : status);
/** True while anything can still change. */
export const isLive = (status: string) => status !== "completed";

/** One required check of the base branch and its evaluated state. */
export interface RequiredCheck { check: string; state: "pending" | "success" | "failed"; text: string; link?: string }
/** GET /pulls/{n}/checks: the newest Run of each Pipeline on the head commit plus the required checks. */
export interface PullChecksDoc { sha: string; pipelines: RunJson[]; required: RequiredCheck[] }
/** The Run state as the StatusIcon variant. */
export function runIcon(status: string, conclusion: string): "ok" | "err" | "run" | "q" | "skip" {
  const s = stateLabel(status, conclusion);
  if (s === "success") return "ok";
  if (s === "failure" || s === "timed_out") return "err";
  if (s === "running" || s === "claimed") return "run";
  if (s === "skipped" || s === "cancelled") return "skip";
  return "q";
}
/** Wall-clock duration such as `1m 12s`, from a start and optional end. */
export function duration(start?: string, end?: string): string {
  if (!start) return "";
  const sec = Math.max(0, Math.round(((end ? Date.parse(end) : Date.now()) - Date.parse(start)) / 1000));
  return sec < 60 ? `${sec}s` : `${Math.floor(sec / 60)}m ${sec % 60}s`;
}

/** Short ref name: `refs/heads/main` → `main`, `refs/pull/7/head` → `#7`. */
export function refLabel(ref: string): string {
  const pr = /^refs\/pull\/(\d+)\//.exec(ref);
  return pr ? `#${pr[1]}` : ref.replace(/^refs\/(heads|tags)\//, "");
}
