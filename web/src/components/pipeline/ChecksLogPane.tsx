import { LogView } from "../LogView";
import { isLive, type JobJson } from "../../lib/runs";
import { useJobLogs } from "../../lib/useJobLogs";

/** Right pane of the Checks tab: the selected Job's log in the shared LogView (SSE while the Job runs); `failureRanges` are the Job's finding ranges for `n` / `p`. */
export function ChecksLogPane({ job, failureRanges }: { job: JobJson; failureRanges?: [number, number][] }) {
  const live = isLive(job.status);
  const { lines } = useJobLogs(job.id, job.attempt, live);
  return <LogView lines={lines} steps={job.steps ?? []} complete={!live} streaming={live} failureRanges={failureRanges} />;
}
