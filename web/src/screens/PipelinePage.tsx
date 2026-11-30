import { useState } from "react";
import { BrowseError } from "../components/BrowseError";
import { EmptyState } from "../components/EmptyState";
import { EventSimulator } from "../components/pipeline/EventSimulator";
import { JobGraph } from "../components/pipeline/JobGraph";
import { PipelineErrors } from "../components/pipeline/PipelineErrors";
import { PipelineHeader } from "../components/pipeline/PipelineHeader";
import { PipelineSidebar } from "../components/pipeline/PipelineSidebar";
import { PipelineSource } from "../components/pipeline/PipelineSource";
import { ScheduleList } from "../components/pipeline/ScheduleList";
import { TriggerList } from "../components/pipeline/TriggerList";
import { Tabs } from "../components/Tabs";
import { encodePath, repoApi, type RefDoc } from "../lib/browse";
import { useKey } from "../lib/useKey";
import { pipelinesApi, type Plan, type PipelineDetail } from "../lib/pipelines";
import { useApiGet } from "../lib/useApiGet";
import { useRepo } from "../lib/useRepo";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";

/**
 * `/{owner}/{repo}/runs/pipelines/{stem}`: one Pipeline. Sidebar of Pipelines, header with ref switcher and Edit link, the errors panel
 * (clicking a finding jumps to its line in Source), and tabs Graph | Source | Triggers. An invalid Pipeline opens on Source and has no
 * graph. Triggers holds the event simulator, whose plan styles the Graph. `e` edits the file.
 */
export function PipelinePage({ owner, repo, stem }: { owner: string; repo: string; stem: string }) {
  const nav = useNavigate();
  const [ref, setRef] = useState(() => new URLSearchParams(window.location.search).get("ref") ?? "");
  const info = useRepo(owner, repo);
  const defBranch = info.data?.repo.default_branch ?? "";
  const refName = ref || defBranch;
  const d = useApiGet<PipelineDetail>(`${pipelinesApi(owner, repo)}/${encodeURIComponent(stem)}${ref ? `?ref=${encodeURIComponent(ref)}` : ""}`);
  const branches = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/branches`);
  const tags = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/tags`);
  const [tab, setTab] = useState<string | null>(null);
  const [jump, setJump] = useState<{ line: number; n: number }>();
  const [plan, setPlan] = useState<Plan | null>(null);
  const det = d.data;
  const editTo = det ? `/${owner}/${repo}/edit/${encodePath(refName)}/${det.path}` : "";
  useKey("e", () => editTo && nav(editTo), !!det);
  const active = tab ?? (det && !det.valid ? "source" : "graph");
  const switchRef = (r: string) => { setRef(r === defBranch ? "" : r); setTab(null); setPlan(null); nav(`/${owner}/${repo}/runs/pipelines/${encodeURIComponent(stem)}${r === defBranch ? "" : `?ref=${encodeURIComponent(r)}`}`, { replace: true }); };
  const refNames = [...(branches.data?.items ?? []), ...(tags.data?.items ?? [])].map((r) => r.name);
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="runs" />
      <div className="flex flex-wrap items-start gap-6">
        <PipelineSidebar owner={owner} repo={repo} active={stem} />
        <div className="min-w-0 flex-1">
          {d.loading && <p className="sub" role="status">Loading…</p>}
          {d.error && <BrowseError error={d.error} home={`/${owner}/${repo}/runs`} />}
          {det && (
            <>
              <PipelineHeader name={det.name} stem={det.stem} path={det.path} format={det.format} errors={det.errors.length} warnings={det.warnings.filter((w) => w.severity === "warning").length}
                refName={refName} refs={refNames} onRef={switchRef} editTo={editTo} />
              <PipelineErrors errors={det.errors} warnings={det.warnings.filter((w) => w.severity === "warning")} onJump={(_, line) => { setTab("source"); setJump({ line, n: (jump?.n ?? 0) + 1 }); }} />
              <Tabs variant="tabs" active={active} onSelect={setTab} items={[{ id: "graph", label: "Graph" }, { id: "source", label: "Source" }, { id: "triggers", label: "Triggers" }]} />
              <div className="pt-3">
                {active === "graph" && (det.graph ? <JobGraph graph={det.graph} plan={plan?.jobs} /> : <EmptyState title="No graph for an invalid Pipeline" hint="Fix the errors above; the Job graph appears once the file validates." />)}
                {active === "source" && <PipelineSource source={det.source} format={det.format} errors={det.errors} jump={jump} />}
                {active === "triggers" && (
                  <>
                    <TriggerList model={det.model} />
                    {det.model?.on?.schedule?.length ? <ScheduleList owner={owner} repo={repo} stem={stem} /> : null}
                    {det.valid && <EventSimulator owner={owner} repo={repo} stem={stem} defaultRef={defBranch || "main"} onPlan={setPlan} />}
                  </>
                )}
              </div>
            </>
          )}
        </div>
      </div>
    </div>
  );
}
