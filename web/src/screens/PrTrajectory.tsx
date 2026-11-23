import { useState } from "react";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";
import { Segmented } from "../components/ui/Segmented";

const KINDS = ["all", "note", "thought", "tool_call", "edit", "command", "test"].map((v) => ({ value: v, label: v === "all" ? "All" : v.replace("_", " ") }));

/**
 * Pull Request › Trajectory* tab (agent features only): a filter Segmented control by step kind, "Expand all" / "Collapse all", and the step rows.
 * Trajectories arrive with Agents (M23); until then the rows are an empty state and M23 fills them in.
 */
export function PrTrajectory() {
  const [kind, setKind] = useState("all");
  const [open, setOpen] = useState(false);
  return (
    <div className="grid gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <Segmented label="Step kind" options={KINDS} value={kind} onChange={setKind} />
        <span className="flex-1" />
        <Button size="sm" variant="outline" aria-pressed={open} onClick={() => setOpen((o) => !o)}>{open ? "Collapse all" : "Expand all"}</Button>
      </div>
      <Card><EmptyState icon="sparkle" title="No Trajectory" description="This Pull Request has no Trajectory attached. Agents attach one when they open or update a Pull Request." /></Card>
    </div>
  );
}
