import { useState } from "react";
import { ChecksJobList } from "../components/pipeline/ChecksJobList";
import { ChecksLogPane } from "../components/pipeline/ChecksLogPane";
import { StatusIcon } from "../components/StatusIcon";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { isLive, type PullChecksDoc, type RunJson } from "../lib/runs";
import { usePoll } from "../lib/usePoll";
import { Link } from "../router/Link";

/**
 * Checks tab of a Pull Request: the newest Run of each Pipeline on the head commit (Jobs on the left, the selected Job's
 * log on the right) and one row per required check of the base branch. Updates live over the Event stream (polling every 2 s while it is paused); Runs that
 * wait for approval (fork pull requests) show "Approve and run".
 */
export function PullChecks({ owner, repo, number }: { owner: string; repo: string; number: number }) {
  const { data, error } = usePoll<PullChecksDoc>(`/repos/${owner}/${repo}/pulls/${number}/checks`, (d) => d.pipelines.some((r) => isLive(r.status)), 2000, { types: ["run.*", "job.*", "pull.updated", "pull.merged"], repo: `${owner}/${repo}` });
  const [picked, setPicked] = useState("");
  if (error && !data) return <p role="alert" className="p-4">Could not load the checks: {error}</p>;
  if (!data) return <p className="sub" role="status">Loading…</p>;
  const jobs = data.pipelines.flatMap((r) => r.jobs ?? []);
  const job = jobs.find((j) => j.id === picked) ?? jobs.find((j) => j.conclusion === "failure") ?? jobs[0];
  const approve = async (run: RunJson) => {
    try { await api("POST", `/repos/${owner}/${repo}/runs/${run.number}/approve`); toast("Run approved"); } catch (e) { toast(errorText(e), "error"); }
  };
  return (
    <div className="grid gap-4">
      {data.required.length > 0 && (
        <Card aria-label="Required checks" className="overflow-hidden">
          <div className="border-b border-border bg-secondary px-3 py-2 text-xs font-semibold">Required checks</div>
          {data.required.map((r) => (
            <div key={r.check} className="flex items-center gap-2 px-3 py-2 text-sm">
              <StatusIcon s={r.state === "success" ? "ok" : r.state === "failed" ? "err" : "q"} />
              {r.link ? <Link to={r.link}>{r.text}</Link> : <span>{r.text}</span>}
            </div>
          ))}
        </Card>
      )}
      <div className="grid items-start gap-4 md:grid-cols-[260px_1fr]">
        <Card aria-label="Jobs" className="overflow-hidden">
          <div className="border-b border-border bg-secondary px-3 py-2 text-xs font-semibold">Jobs</div>
          {data.pipelines.length === 0
            ? <EmptyState icon="play" title="No checks yet" description="Runs triggered by the head commit will be listed here." />
            : <ChecksJobList owner={owner} repo={repo} pipelines={data.pipelines} required={data.required} selected={job?.id ?? ""} onSelect={setPicked} onApprove={approve} />}
        </Card>
        <Card aria-label="Job log" className="overflow-hidden">
          {job ? <ChecksLogPane key={`${job.id}:${job.attempt}`} job={job} />
            : <EmptyState icon="terminal" title="No checks have run on this Pull Request yet" description="Select a Job to read its log. Runs triggered by the head commit will appear here." />}
        </Card>
      </div>
    </div>
  );
}
