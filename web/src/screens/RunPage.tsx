import { useState } from "react";
import { ArtifactsPanel } from "../components/pipeline/ArtifactsPanel";
import { ApprovalBanner } from "../components/pipeline/ApprovalBanner";
import { JobGraph } from "../components/pipeline/JobGraph";
import { PipelineSource } from "../components/pipeline/PipelineSource";
import { RunActions } from "../components/pipeline/RunActions";
import { RunJobPanel } from "../components/pipeline/RunJobPanel";
import { RunnerBanner } from "../components/pipeline/RunnerBanner";
import { RunStatCards } from "../components/pipeline/RunStatCards";
import { RunStatusIcon } from "../components/pipeline/RunStatusIcon";
import { RunReleaseCard } from "../components/releases/RunReleaseCard";
import { toast } from "../components/toastBus";
import { Card } from "../components/ui/Card";
import { Tabs } from "../components/ui/Tabs";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { ArtifactJson } from "../lib/artifacts";
import { keyState, runGraph } from "../lib/runGraph";
import { isLive, refLabel, type RunJson } from "../lib/runs";
import { usePoll } from "../lib/usePoll";
import { useApiGet } from "../lib/useApiGet";
import { FailuresTab } from "../components/failures/FailuresTab";
import type { RunBundle } from "../lib/failures";
import { Link } from "../router/Link";

/**
 * A Run: header (status, title, `Pipeline #n`), trigger line, approval and stuck-queue hints, Cancel / Re-run ▾, stat cards, the Job
 * graph with live state (matrix Jobs collapse to ×N with a status mix) and tabs Logs (the selected Job), Failures (completed Runs with findings) and Pipeline source (the frozen file).
 * Updates live over the Event stream, polling every 2 s while it is paused.
 */
export function RunPage({ owner, repo, n }: { owner: string; repo: string; n: string }) {
  const url = `/repos/${owner}/${repo}/runs/${n}`;
  const [tick, setTick] = useState(0);
  const { data, error } = usePoll<RunJson>(`${url}?t=${tick}`, (r) => isLive(r.status), 2000, { types: ["run.*", "job.*"], repo: `${owner}/${repo}` });
  const arts = usePoll<{ artifacts: ArtifactJson[] }>(`${url}/artifacts?t=${tick}`, () => !!data && isLive(data.status), 2000, { types: ["run.*"], repo: `${owner}/${repo}` });
  const fails = useApiGet<RunBundle>(data && !isLive(data.status) ? `${url}/failures?t=${tick}` : null).data;
  const [tab, setTab] = useState("logs");
  const [key, setKey] = useState<string | null>(null);
  if (error && !data) return <p role="alert" className="p-4">Could not load this Run: {error}</p>;
  if (!data) return <p className="p-4">Loading…</p>;
  const jobs = data.jobs ?? [];
  const graph = runGraph(jobs);
  const live = Object.fromEntries(graph.nodes.map((nd) => [nd.key, keyState(jobs, nd.key)]));
  const selectedKey = key ?? jobs.find((j) => j.conclusion === "failure")?.key ?? jobs.find((j) => j.status === "running")?.key ?? jobs[0]?.key;
  const instances = jobs.filter((j) => j.key === selectedKey);
  const stuck = jobs.filter((j) => j.hint);
  const approve = async () => { try { await api("POST", `${url}/approve`); toast("Run approved"); setTick((t) => t + 1); } catch (e) { toast(errorText(e), "error"); } };
  return (
    <section aria-label="Run" className="flex flex-col gap-3">
      <header className="flex flex-wrap items-center gap-3 pt-2">
        <RunStatusIcon status={data.status} conclusion={data.conclusion} />
        <h2 className="m-0 min-w-0 flex-1 truncate text-lg">{data.title || data.pipeline_name} <span className="text-sm font-normal text-muted-foreground">{data.pipeline_name || data.pipeline} #{data.number}</span></h2>
        <RunActions owner={owner} repo={repo} run={data} canWrite={!!data.can_write} onChange={() => setTick((t) => t + 1)} />
      </header>
      <p className="m-0 text-xs text-muted-foreground">
        {data.trigger} · <code>{refLabel(data.ref)}</code> · <Link to={`/${owner}/${repo}/commit/${data.sha}`}><code>{data.sha.slice(0, 7)}</code></Link> · Embedded Runner, Docker
        {data.rerun_of_run_id && <> · re-run</>}{data.queued_reason && <> · {data.queued_reason}</>}{data.reason && data.status === "completed" && <> · {data.reason}</>}
      </p>
      <RunnerBanner notice={data.status === "queued" ? data.runner_notice : undefined} />
      <ApprovalBanner approval={data.approval} canWrite={!!data.can_write} onApprove={approve} />
      {stuck.length > 0 && <p role="status" className="m-0 text-xs">{stuck[0].hint}</p>}
      <RunStatCards run={data} artifacts={arts.data?.artifacts.length} />
      {jobs.length > 0 && <JobGraph graph={graph} live={live} onSelectKey={(k) => { setKey(k); setTab("logs"); }} />}
      <RunReleaseCard owner={owner} repo={repo} n={data.number} done={!isLive(data.status)} canWrite={!!data.can_write} />
      <Tabs label="Run" value={tab} onChange={setTab} tabs={[{ id: "logs", label: "Logs" }, ...(fails && fails.summary.errors + fails.summary.warnings + fails.summary.notes > 0 ? [{ id: "failures", label: "Failures", count: fails.summary.errors }] : []), { id: "artifacts", label: "Artifacts" }, { id: "source", label: "Pipeline source" }]} />
      <Card className="overflow-hidden">
        {tab === "logs"
          ? <RunJobPanel key={selectedKey} owner={owner} repo={repo} n={data.number} instances={instances} failureJobs={fails?.jobs} />
          : tab === "failures" && fails ? <FailuresTab bundle={fails} owner={owner} repo={repo} />
          : tab === "artifacts" ? <ArtifactsPanel artifacts={arts.data?.artifacts ?? []} />
          : data.source ? <PipelineSource source={data.source} format={data.pipeline_format ?? "yaml"} errors={[]} /> : <p className="m-0 p-3 text-[13px]">The Pipeline source was not recorded for this Run.</p>}
      </Card>
    </section>
  );
}
