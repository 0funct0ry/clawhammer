import type { Graph } from "../lib/browse";

const W = 14, H = 34;
const x = (c: number) => 8 + c * W;

/**
 * One row of the history lane graph (SPEC §8.1): a dot at the commit's lane and lines from this
 * row's lanes to the next row's, from the server's `Graph` data. `agent` tints the dot violet.
 */
export function LaneGraph({ graph, agent = false }: { graph?: Graph; agent?: boolean }) {
  if (!graph) return <svg width={20} height={H} aria-hidden="true" />;
  const w = Math.max(graph.cols, graph.col + 1) * W + 8;
  return (
    <svg width={w} height={H} aria-hidden="true" data-testid="lane-graph">
      {graph.edges.map((e, i) => (
        <path key={i} d={`M${x(e.from)} ${H / 2}L${x(e.to)} ${H}`} stroke="var(--border)" strokeWidth={2} fill="none" />
      ))}
      <path d={`M${x(graph.col)} 0V${H / 2}`} stroke="var(--border)" strokeWidth={2} />
      <circle cx={x(graph.col)} cy={H / 2} r={4.5} fill="var(--card)" stroke={agent ? "var(--agent)" : "var(--primary)"} strokeWidth={2} />
    </svg>
  );
}
