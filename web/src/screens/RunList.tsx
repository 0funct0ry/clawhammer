import { useEffect, useMemo, useState } from "react";
import { EmptyState } from "../components/EmptyState";
import { PipelineSidebar } from "../components/pipeline/PipelineSidebar";
import { RunFilters, NO_FILTERS, type RunFilterState } from "../components/pipeline/RunFilters";
import { RunPipelineDialog } from "../components/pipeline/RunPipelineDialog";
import { RunRow } from "../components/pipeline/RunRow";
import { RunnerBanner } from "../components/pipeline/RunnerBanner";
import { Box } from "../components/Box";
import { Button } from "../components/ui/Button";
import { api } from "../lib/api";
import { isLive, refLabel, type RunJson, type RunsPage } from "../lib/runs";
import { usePoll } from "../lib/usePoll";
import { RepoHead } from "../parts/RepoHead";

const PAGE = 30;

/** Maps the filter menus to server query parameters (Status splits into status and conclusion). */
export function runQuery(f: RunFilterState, extra: Record<string, string> = {}): string {
  const p = new URLSearchParams({ limit: String(PAGE), ...extra });
  if (f.pipeline) p.set("pipeline", f.pipeline);
  if (f.branch) p.set("ref", `refs/heads/${f.branch}`);
  if (f.trigger) p.set("trigger", f.trigger);
  if (f.status === "queued" || f.status === "running") p.set("status", f.status);
  else if (f.status) p.set("conclusion", f.status);
  return p.toString();
}

/**
 * Runs list, per Repository (`/:owner/:repo/runs`, with the Pipelines sidebar and the Run Pipeline button for writers) or across every
 * Repository you can read (`/runs`). Filter box and menus (Pipeline, Branch, Status, Trigger), "Load more" paging, the runtime banner
 * when the embedded Runner cannot reach Docker or Podman, and live status over the Event stream (a 2 s refresh while it is paused and any Run is live).
 */
export function RunList({ owner, repo }: { owner?: string; repo?: string }) {
  const scoped = !!owner && !!repo;
  const [filters, setFilters] = useState<RunFilterState>(NO_FILTERS);
  const [extra, setExtra] = useState<RunJson[]>([]);
  const [more, setMore] = useState(true);
  const [dialog, setDialog] = useState(false);
  const base = scoped ? `/repos/${owner}/${repo}/runs` : "/runs";
  const path = `${base}?${runQuery(filters)}`;
  const { data, error } = usePoll<RunsPage>(path, (d) => d.runs.some((r) => isLive(r.status)), 2000, { types: ["run.*"], repo: scoped ? `${owner}/${repo}` : undefined });
  useEffect(() => { setExtra([]); setMore(true); }, [path]);
  const runs = useMemo(() => [...(data?.runs ?? []), ...extra], [data, extra]);
  const q = filters.q.trim().toLowerCase();
  const shown = q ? runs.filter((r) => `${r.title} ${r.pipeline} ${refLabel(r.ref)} ${r.trigger}`.toLowerCase().includes(q)) : runs;
  const loadMore = async () => {
    const last = runs[runs.length - 1];
    if (!last) return;
    const cursor = scoped ? { before: String(last.number) } : { before: last.id };
    const page = await api<RunsPage>("GET", `${base}?${runQuery(filters, cursor)}`);
    setExtra((e) => [...e, ...page.runs]);
    if (page.runs.length < PAGE) setMore(false);
  };
  const branches = [...new Set(runs.map((r) => r.ref).filter((r) => r.startsWith("refs/heads/")).map(refLabel))];
  const pipelines = [...new Set(runs.map((r) => r.pipeline))];
  const empty = <EmptyState title="No Runs yet" hint={<>Add <code>.clawhammer/pipeline.yaml</code> or <code>.toml</code> to start one.</>} />;
  const body = (
    <div className="min-w-0 flex-1">
      <RunnerBanner notice={data?.runner_notice} />
      {error && !data ? <p role="alert" className="p-4">Could not load Runs: {error}</p> : !data ? <p className="sub" role="status">Loading…</p> : runs.length === 0 && filters === NO_FILTERS ? (<>{scoped && data.can_write && <div className="flex justify-end"><Button onClick={() => setDialog(true)}>Run Pipeline</Button></div>}{empty}</>) : (
        <>
          <div className="flex items-start gap-2"><div className="flex-1"><RunFilters value={filters} onChange={setFilters} pipelines={pipelines} branches={branches} /></div>
            {scoped && data.can_write && <Button onClick={() => setDialog(true)}>Run Pipeline</Button>}</div>
          <Box><div className="list">
            {shown.map((r) => <RunRow key={r.id} run={r} owner={r.owner ?? owner ?? ""} repo={r.repo ?? repo ?? ""} showRepo={!scoped} />)}
            {shown.length === 0 && <div className="empty">No Runs match these filters.</div>}
          </div></Box>
          {more && runs.length >= PAGE && <div className="mt-3 text-center"><Button variant="outline" onClick={loadMore}>Load more</Button></div>}
        </>
      )}
    </div>
  );
  return (
    <div className="page">
      {scoped ? <RepoHead owner={owner} repo={repo} tab="runs" /> : <h1 className="h1">Runs</h1>}
      {scoped ? <div className="flex flex-wrap items-start gap-6"><PipelineSidebar owner={owner} repo={repo} active="all" />{body}</div> : body}
      {scoped && <RunPipelineDialog owner={owner} repo={repo} open={dialog} onClose={() => setDialog(false)} />}
    </div>
  );
}

