import { useState } from "react";
import type { Graph, JobPlan } from "../../lib/pipelines";
import { JobDetailPanel } from "./JobDetailPanel";
import { JobNode, NODE_H, NODE_W } from "./JobNode";

const GAP_X = 70;
const GAP_Y = 22;
const PAD = 12;

/**
 * Job DAG as SVG: one column per longest `needs` depth, rows in declaration order, matrix Jobs as a single node with a ×N badge.
 * Clicking a Job opens `JobDetailPanel` beside the graph. When a `plan` is given (the event simulator), skipped and conditional
 * Jobs are styled and a Job that is not selected-by-plan stays faded. With `live` (a Run page) each node shows its rolled-up state colour and
 * a status mix for matrix Jobs, and selecting a node reports its key through `onSelectKey` instead of opening the plan panel.
 */
export function JobGraph({ graph, plan, live, onSelectKey }: { graph: Graph; plan?: JobPlan[]; live?: Record<string, { status: string; conclusion: string; mix: Record<string, number> }>; onSelectKey?: (key: string | null) => void }) {
  const [sel, setSel] = useState<string | null>(null);
  const cols = new Map<number, string[]>();
  for (const n of graph.nodes) cols.set(n.depth, [...(cols.get(n.depth) ?? []), n.key]);
  const pos = new Map<string, { x: number; y: number }>();
  let maxRows = 0;
  for (const [d, keys] of cols) {
    keys.forEach((k, i) => pos.set(k, { x: PAD + d * (NODE_W + GAP_X), y: PAD + i * (NODE_H + GAP_Y) }));
    maxRows = Math.max(maxRows, keys.length);
  }
  const width = PAD * 2 + (Math.max(0, ...cols.keys()) + 1) * NODE_W + Math.max(0, ...cols.keys()) * GAP_X;
  const height = PAD * 2 + maxRows * NODE_H + Math.max(0, maxRows - 1) * GAP_Y;
  const stateOf = (key: string) => {
    const inst = plan?.filter((j) => j.key === key) ?? [];
    if (inst.length === 0) return { state: undefined, conditional: false };
    return { state: inst.every((j) => j.state === "skipped") ? ("skipped" as const) : inst[0].state, conditional: inst.some((j) => j.conditional) };
  };
  const node = graph.nodes.find((n) => n.key === sel);
  return (
    <div className="flex flex-wrap items-start gap-4">
      <div className="min-w-0 flex-1 overflow-x-auto rounded-lg border border-border bg-card p-1">
        <svg width={width} height={height} viewBox={`0 0 ${width} ${height}`} role="group" aria-label="Job graph">
          {graph.edges.map((e) => {
            const a = pos.get(e.from), b = pos.get(e.to);
            if (!a || !b) return null;
            const x1 = a.x + NODE_W, y1 = a.y + NODE_H / 2, x2 = b.x, y2 = b.y + NODE_H / 2, mx = (x1 + x2) / 2;
            return <path key={`${e.from}>${e.to}`} data-edge={`${e.from}>${e.to}`} d={`M${x1},${y1} C${mx},${y1} ${mx},${y2} ${x2},${y2}`} fill="none" stroke="var(--border)" strokeWidth={1.5} />;
          })}
          {graph.nodes.map((n) => {
            const p = pos.get(n.key)!;
            const s = stateOf(n.key);
            return <JobNode key={n.key} node={n} x={p.x} y={p.y} selected={sel === n.key} state={s.state} conditional={s.conditional} live={live?.[n.key]} onSelect={(k) => { const next = sel === k ? null : k; setSel(next); onSelectKey?.(next); }} />;
          })}
        </svg>
      </div>
      {node && !live && <JobDetailPanel node={node} instances={plan?.filter((j) => j.key === node.key)} onClose={() => setSel(null)} />}
    </div>
  );
}
