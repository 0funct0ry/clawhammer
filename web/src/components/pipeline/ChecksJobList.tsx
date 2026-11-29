import { StatusIcon } from "../StatusIcon";
import { Link } from "../../router/Link";
import { duration, runIcon, type JobJson, type RequiredCheck, type RunJson } from "../../lib/runs";

/**
 * Left pane of the Checks tab: each Pipeline's newest Run with its Jobs (status icon, name, duration).
 * Jobs that satisfy a required check carry a "Required" badge; clicking a Job selects it. `View Run`
 * links to the Run page. Runs waiting for approval show the approval banner above their Jobs.
 */
export function ChecksJobList({ owner, repo, pipelines, required, selected, onSelect, onApprove }: {
  owner: string; repo: string; pipelines: RunJson[]; required: RequiredCheck[]; selected: string; onSelect: (jobId: string) => void; onApprove: (run: RunJson) => void;
}) {
  const isRequired = (stem: string, j: JobJson) => required.some((r) => r.check === `${stem}/${j.key}`);
  return (
    <div>
      {pipelines.map((run) => (
        <section key={run.id} aria-label={`Pipeline ${run.pipeline}`}>
          <div className="flex items-center gap-2 border-b border-border bg-secondary px-3 py-2 text-xs font-semibold">
            <StatusIcon s={runIcon(run.status, run.conclusion)} />
            <span className="flex-1 truncate">{run.pipeline_name || run.pipeline}</span>
            <Link to={`/${owner}/${repo}/runs/${run.number}`} className="font-normal">View Run</Link>
          </div>
          {run.approval === "required" && (
            <div role="status" className="flex items-center gap-2 border-b border-border px-3 py-2 text-xs">
              <span className="flex-1">This Run is waiting for approval.</span>
              <button type="button" onClick={() => onApprove(run)} className="rounded border border-border px-2 py-0.5">Approve and run</button>
            </div>
          )}
          <ul className="m-0 list-none p-0">
            {(run.jobs ?? []).map((j) => (
              <li key={j.id}>
                <button type="button" aria-current={selected === j.id ? "true" : undefined} onClick={() => onSelect(j.id)}
                  className={`flex w-full items-center gap-2 px-3 py-2 text-left text-sm ${selected === j.id ? "bg-accent" : ""}`}>
                  <StatusIcon s={runIcon(j.status, j.conclusion)} />
                  <span className="flex-1 truncate">{j.name || j.key}</span>
                  {isRequired(run.pipeline, j) && <span className="rounded border border-border px-1 text-[11px]">Required</span>}
                  <span className="text-xs text-muted-foreground">{duration(j.started_at, j.finished_at)}</span>
                </button>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}
