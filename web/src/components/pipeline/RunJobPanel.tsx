import { useState } from "react";
import { ChecksLogPane } from "./ChecksLogPane";
import { RunStatusIcon } from "./RunStatusIcon";
import { Link } from "../../router/Link";
import type { JobJson } from "../../lib/runs";
import { failureRanges, type FailureJob } from "../../lib/failures";
import { FailuresStrip } from "../failures/FailuresStrip";

/**
 * The Logs tab of the Run page for one Job key: when it is a matrix, a button per instance; then the selected instance's log
 * in the shared LogView, a link to its own page, the stuck-queue hint when no Runner can take it, and (M15) the Job's failures strip and finding ranges for `n` / `p`.
 */
export function RunJobPanel({ owner, repo, n, instances, failureJobs }: { owner: string; repo: string; n: number; instances: JobJson[]; failureJobs?: FailureJob[] }) {
  const [picked, setPicked] = useState("");
  const job = instances.find((j) => j.id === picked) ?? instances.find((j) => j.conclusion === "failure") ?? instances[0];
  const fj = failureJobs?.find((f) => f.job_id === job?.id);
  if (!job) return <p className="p-3 text-[13px]">Select a Job to read its log.</p>;
  return (
    <div>
      {instances.length > 1 && (
        <div role="group" aria-label="Matrix instances" className="flex flex-wrap gap-1 border-b border-border p-2">
          {instances.map((j) => (
            <button key={j.id} type="button" aria-pressed={j.id === job.id} onClick={() => setPicked(j.id)} className="inline-flex items-center gap-1 rounded border border-border px-2 py-0.5 text-xs aria-pressed:bg-accent">
              <RunStatusIcon status={j.status} conclusion={j.conclusion} />{j.name || j.instance_id}
            </button>
          ))}
        </div>
      )}
      <div className="flex items-center gap-2 border-b border-border px-3 py-2 text-xs">
        <RunStatusIcon status={job.status} conclusion={job.conclusion} /><b>{job.name || job.key}</b>
        {job.reason && <span className="text-muted-foreground">{job.reason}</span>}
        <span className="flex-1" />
        <Link to={`/${owner}/${repo}/runs/${n}/jobs/${job.id}`}>Open Job page</Link>
      </div>
      {job.hint && <p role="status" className="m-0 border-b border-border px-3 py-2 text-xs">{job.hint}</p>}
      {fj && <FailuresStrip entries={fj.failures} />}
      <ChecksLogPane key={`${job.id}:${job.attempt}:${job.status}`} job={job} failureRanges={fj ? failureRanges(fj.failures) : undefined} />
    </div>
  );
}
