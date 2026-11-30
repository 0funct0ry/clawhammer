import { useState } from "react";
import { CacheChips } from "../components/pipeline/CacheChips";
import { LogView } from "../components/LogView";
import { Link } from "../router/Link";
import { isLive, stateLabel, type JobDetail } from "../lib/runs";
import { useJobLogs } from "../lib/useJobLogs";
import { usePoll } from "../lib/usePoll";
import { useApiGet } from "../lib/useApiGet";
import { FailuresStrip } from "../components/failures/FailuresStrip";
import { failureRanges, type FailureEntry } from "../lib/failures";

/**
 * One Job: header with state, attempt switcher (after a retry), a logs.txt download and the Step-sectioned LogView.
 * Status updates live over the Event stream (polls every 2 s while it is paused); running Jobs tail the log over SSE.
 */
export function JobPage({ owner, repo, n, jobId }: { owner: string; repo: string; n: string; jobId: string }) {
  const { data, error } = usePoll<JobDetail>(`/jobs/${jobId}`, (d) => isLive(d.job.status), 2000, { types: ["job.*", "run.*"], repo: `${owner}/${repo}` });
  const [picked, setPicked] = useState<number | null>(null);
  const job = data?.job;
  const attempt = picked ?? job?.attempt ?? 1;
  const live = !!job && isLive(job.status) && attempt === job.attempt;
  const { lines } = useJobLogs(jobId, attempt, live);
  const done = !!job && !isLive(job.status);
  const fails = useApiGet<{ failures: FailureEntry[] }>(done ? `/repos/${owner}/${repo}/jobs/${jobId}/failures` : null).data?.failures ?? [];
  if (error && !data) return <p role="alert" className="p-4">Could not load this Job: {error}</p>;
  if (!job || !data) return <p className="p-4">Loading…</p>;
  return (
    <section aria-label="Job">
      <header className="flex flex-wrap items-center gap-3 py-2">
        <Link to={`/${owner}/${repo}/runs/${n}`} className="text-sm">← Run #{n}</Link>
        <h2 className="m-0 text-base">{job.name || job.key}</h2>
        <span className="chip">{stateLabel(job.status, job.conclusion)}</span>
        {job.reason && <span className="text-xs">{job.reason}</span>}
        <span className="flex-1" />
        {data.attempt > 1 && (
          <div role="group" aria-label="Attempt" className="flex items-center gap-1 text-xs">
            Attempt
            {Array.from({ length: data.attempt }, (_, i) => (
              <button key={i} type="button" aria-pressed={attempt === i + 1} onClick={() => setPicked(i + 1)} className="rounded border border-[var(--border)] px-2 py-0.5">{i + 1}</button>
            ))}
          </div>
        )}
        <a href={`/api/v1/jobs/${jobId}/logs.txt?attempt=${attempt}`} className="text-sm" download>Download logs</a>
      </header>
      {data.cache_results && data.cache_results.length > 0 && <div className="pb-2"><CacheChips results={data.cache_results} /></div>}
      <FailuresStrip entries={fails} />
      <LogView lines={lines} steps={job.steps ?? []} complete={!live} streaming={live} truncated={data.log_truncated} expired={data.logs_expired} failureRanges={failureRanges(fails)} />
    </section>
  );
}
