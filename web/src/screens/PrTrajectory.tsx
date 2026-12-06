import { useState } from "react";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";
import { Segmented } from "../components/ui/Segmented";
import { PlanPanel } from "../components/PlanPanel";
import { TrajectoryTimeline } from "../components/TrajectoryTimeline";
import { summaryText, type StepKind, type Trajectory } from "../lib/trajectories";
import { pullPath } from "../lib/pulls";

const KINDS = ["all", "note", "thought", "tool_call", "tool_result", "edit", "command", "test", "decision"].map((v) => ({ value: v, label: v === "all" ? "All" : v.replace("_", " ") }));

/**
 * Pull Request › Trajectory tab (agent features only): the Plan card(s) on the Pull Request, a banner naming the uploading
 * Agent and the summary, a Segmented filter by step kind, "Expand all" / "Collapse all", and the timeline with durations.
 * Edit steps jump to the file in the diff and command steps to their Run. Shows an empty state while no Trajectory is attached.
 */
export function PrTrajectory({ owner, repo, number, trajectory, loading }: { owner: string; repo: string; number: number; trajectory?: Trajectory | null; loading?: boolean }) {
  const [kind, setKind] = useState("all");
  const [open, setOpen] = useState(false);
  const steps = trajectory?.steps ?? [];
  return (
    <div className="grid gap-3">
      <PlanPanel owner={owner} repo={repo} number={number} />
      {trajectory && <p className="hint" role="status">Uploaded by @{trajectory.agent}{trajectory.client ? ` (${trajectory.client})` : ""} · {summaryText(trajectory.summary)}</p>}
      <div className="flex flex-wrap items-center gap-2">
        <Segmented label="Step kind" options={KINDS} value={kind} onChange={setKind} />
        <span className="flex-1" />
        <Button size="sm" variant="outline" aria-pressed={open} onClick={() => setOpen((o) => !o)}>{open ? "Collapse all" : "Expand all"}</Button>
      </div>
      {trajectory ? (
        <Card><TrajectoryTimeline steps={steps} kind={kind as "all" | StepKind} expandAll={open} filesHref={pullPath(owner, repo, number, "files")} runHref={(n) => `/${owner}/${repo}/runs/${n}`} /></Card>
      ) : (
        <Card><EmptyState icon="sparkle" title={loading ? "Loading…" : "No Trajectory"} description={loading ? undefined : "This Pull Request has no Trajectory attached. Agents attach one when they open or update a Pull Request."} /></Card>
      )}
    </div>
  );
}
