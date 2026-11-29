import { RunStatusIcon } from "./RunStatusIcon";
import { ago } from "../../lib/browse";
import { duration, refLabel, type RunJson } from "../../lib/runs";
import { Link } from "../../router/Link";

/**
 * One row of the Runs list: status icon, title linking to the Run, `Pipeline #n`, trigger and ref chips, actor, duration and age.
 * `showRepo` prefixes owner/repo for the cross-Repository list. Rows carry `data-row` so j/k/o work.
 */
export function RunRow({ run, owner, repo, showRepo }: { run: RunJson; owner: string; repo: string; showRepo?: boolean }) {
  const to = `/${owner}/${repo}/runs/${run.number}`;
  const waiting = run.queued_reason || (run.approval === "required" ? "waiting for approval" : "");
  return (
    <Link to={to} data-row="" className="flex items-center gap-3 border-b border-border-subtle px-4 py-2.5 text-foreground no-underline last:border-0 hover:bg-accent">
      <RunStatusIcon status={run.status} conclusion={run.conclusion} />
      <div className="min-w-0 flex-1">
        <div className="truncate font-semibold">{run.title || run.pipeline_name}</div>
        <div className="text-xs text-muted-foreground">
          {showRepo && <>{owner}/{repo} · </>}{run.pipeline_name || run.pipeline} #{run.number}
          {waiting && <> · {waiting}</>}
        </div>
      </div>
      <span className="rounded border border-border px-1.5 text-[11px]">{run.trigger}</span>
      {run.ref && <code className="rounded bg-muted px-1.5 text-[11px]">{refLabel(run.ref)}</code>}
      <span className="w-14 text-right text-xs text-muted-foreground">{duration(run.started_at, run.completed_at)}</span>
      <span className="w-20 text-right text-xs text-muted-foreground">{ago(run.created_at)}</span>
    </Link>
  );
}
