import { RunStatusIcon } from "./RunStatusIcon";
import { duration, stateLabel, type RunJson } from "../../lib/runs";

/** The three stat cards of the Run page: Status (icon and label), Duration and Jobs (passed of total). */
export function RunStatCards({ run }: { run: RunJson }) {
  const jobs = run.jobs ?? [];
  const passed = jobs.filter((j) => j.status === "completed" && (j.conclusion === "success" || j.conclusion === "skipped")).length;
  const card = (label: string, body: React.ReactNode) => (
    <div className="rounded-lg border border-border bg-card px-4 py-3"><div className="text-[11px] font-semibold uppercase tracking-wide text-subtle">{label}</div><div className="mt-1 flex items-center gap-2 text-base font-semibold">{body}</div></div>
  );
  return (
    <div className="grid gap-3 sm:grid-cols-3" aria-label="Run summary">
      {card("Status", <><RunStatusIcon status={run.status} conclusion={run.conclusion} />{stateLabel(run.status, run.conclusion).replace("_", " ")}</>)}
      {card("Duration", run.started_at ? duration(run.started_at, run.completed_at) : "–")}
      {card("Jobs", `${passed} of ${jobs.length} passed`)}
    </div>
  );
}
