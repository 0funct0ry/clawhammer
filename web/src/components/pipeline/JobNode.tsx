import type { GraphNode } from "../../lib/pipelines";

export const NODE_W = 180;
export const NODE_H = 52;

/**
 * One Job in the graph (an SVG group at x, y): name, image, and a ×N badge for matrix Jobs. `state` styles planned results:
 * skipped is dashed and faded, conditional ("runs if …") is dashed with a ? mark. Activating it (click or Enter) selects the Job.
 */
export function JobNode({ node, x, y, selected, state, conditional, live, onSelect }: {
  node: GraphNode; x: number; y: number; selected?: boolean; state?: "queued" | "blocked" | "skipped"; conditional?: boolean; live?: { status: string; conclusion: string; mix: Record<string, number> }; onSelect: (key: string) => void;
}) {
  const result = live ? (live.status === "completed" ? live.conclusion : live.status) : "";
  const tone = { success: "var(--success)", failure: "var(--destructive)", timed_out: "var(--destructive)", running: "var(--primary)", claimed: "var(--primary)" }[result] ?? "";
  const skipped = state === "skipped";
  return (
    <g transform={`translate(${x},${y})`} role="button" tabIndex={0} aria-label={`Job ${node.name}${node.matrix_size > 1 ? `, ${node.matrix_size} instances` : ""}${skipped ? ", skipped" : ""}${conditional ? ", conditional" : ""}${result ? `, ${result.replace("_", " ")}` : ""}`}
      aria-pressed={!!selected} onClick={() => onSelect(node.key)} onKeyDown={(e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); onSelect(node.key); } }}
      style={{ cursor: "pointer", opacity: skipped ? 0.55 : 1, outline: "none" }} data-state={state ?? ""}>
      <rect width={NODE_W} height={NODE_H} rx={8} fill="var(--card)" stroke={selected ? "var(--primary)" : tone || "var(--border)"} strokeWidth={selected ? 2 : 1.2} strokeDasharray={skipped || conditional ? "5 4" : undefined} />
      <text x={12} y={21} fontSize={13} fontWeight={600} fill="var(--foreground)">{node.name.length > 20 ? `${node.name.slice(0, 19)}…` : node.name}</text>
      <text x={12} y={39} fontSize={11} fill="var(--muted-foreground)">{node.image ? (node.image.length > 24 ? `${node.image.slice(0, 23)}…` : node.image) : `${node.steps} step${node.steps === 1 ? "" : "s"}`}</text>
      {node.matrix_size > 1 && (
        <g transform={`translate(${NODE_W - 38},8)`}><rect width={30} height={18} rx={9} fill="var(--primary-soft)" /><text x={15} y={13} textAnchor="middle" fontSize={11} fontWeight={700} fill="var(--primary)">×{node.matrix_size}</text></g>
      )}
      {live && <text x={12} y={NODE_H - 3} fontSize={10} fill={tone || "var(--muted-foreground)"}>{Object.entries(live.mix).map(([k, n]) => `${n} ${k.replace("_", " ")}`).join(" · ")}</text>}
      {conditional && <text x={NODE_W - 16} y={NODE_H - 8} fontSize={13} fontWeight={700} fill="var(--warning)">?</text>}
    </g>
  );
}
