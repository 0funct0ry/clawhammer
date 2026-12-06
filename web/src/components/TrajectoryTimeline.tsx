import { useState } from "react";
import { stepDurations, type StepKind, type TrajectoryStep as Step } from "../lib/trajectories";
import { TrajectoryStep } from "./TrajectoryStep";

/**
 * The Trajectory step list for one kind filter (`all` or a kind). `expandAll` opens every step except `thought` ones,
 * which the reader opens individually. Durations come from the gaps between steps in the full list, so filtering
 * never changes them. Shows "No steps of this kind" when the filter matches nothing.
 */
export function TrajectoryTimeline({ steps, kind, expandAll, filesHref, runHref }: { steps: Step[]; kind: "all" | StepKind; expandAll: boolean; filesHref?: string; runHref?: (n: number) => string }) {
  const [opened, setOpened] = useState<Record<number, boolean>>({});
  const durations = stepDurations(steps);
  const rows = steps.map((s, i) => ({ s, i })).filter(({ s }) => kind === "all" || s.kind === kind);
  if (rows.length === 0) return <p className="hint" style={{ padding: 12 }}>No steps of this kind</p>;
  return (
    <div className="traj" role="list">
      {rows.map(({ s, i }) => (
        <div role="listitem" key={i}>
          <TrajectoryStep step={s} duration={durations[i]} open={opened[i] ?? (expandAll && s.kind !== "thought")} filesHref={filesHref} runHref={runHref}
            onToggle={() => setOpened((o) => ({ ...o, [i]: !(o[i] ?? (expandAll && s.kind !== "thought")) }))} />
        </div>
      ))}
    </div>
  );
}
