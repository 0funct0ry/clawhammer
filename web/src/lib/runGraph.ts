import type { Graph } from "./pipelines";
import type { JobJson } from "./runs";

/**
 * Builds the Job graph of a Run from its Job rows: one node per Job key (matrix instances collapse into a ×N node),
 * edges from `needs` (which list instance ids), depth = longest `needs` chain.
 */
export function runGraph(jobs: JobJson[]): Graph {
  const keyOf = new Map(jobs.map((j) => [j.instance_id, j.key]));
  const keys: string[] = [];
  const count = new Map<string, number>();
  const needs = new Map<string, Set<string>>();
  const steps = new Map<string, number>();
  const name = new Map<string, string>();
  for (const j of jobs) {
    if (!count.has(j.key)) { keys.push(j.key); needs.set(j.key, new Set()); steps.set(j.key, j.steps?.length ?? 0); name.set(j.key, j.name || j.key); }
    count.set(j.key, (count.get(j.key) ?? 0) + 1);
    let n: string[] = [];
    try { const parsed: unknown = JSON.parse(j.needs ?? "[]"); if (Array.isArray(parsed)) n = parsed as string[]; } catch { /* no needs */ } // a Job without `needs` is stored as "null"
    for (const id of n) { const k = keyOf.get(id); if (k && k !== j.key) needs.get(j.key)!.add(k); }
  }
  const depth = new Map<string, number>();
  const d = (k: string, seen: string[] = []): number => {
    if (depth.has(k)) return depth.get(k)!;
    if (seen.includes(k)) return 0;
    const v = Math.max(-1, ...[...(needs.get(k) ?? [])].map((p) => d(p, [...seen, k]))) + 1;
    depth.set(k, v);
    return v;
  };
  return {
    nodes: keys.map((k) => ({ key: k, name: count.get(k)! > 1 ? k : name.get(k)!, needs: [...needs.get(k)!], matrix_size: count.get(k)!, steps: steps.get(k)!, depth: d(k) })),
    edges: keys.flatMap((k) => [...needs.get(k)!].map((p) => ({ from: p, to: k }))),
  };
}

/** Rolled-up status of all instances of a Job key, worst first: failure > running > queued > cancelled > success > skipped. */
export function keyState(jobs: JobJson[], key: string): { status: string; conclusion: string; mix: Record<string, number> } {
  const own = jobs.filter((j) => j.key === key);
  const label = (j: JobJson) => (j.status === "completed" ? j.conclusion : j.status);
  const mix: Record<string, number> = {};
  for (const j of own) mix[label(j)] = (mix[label(j)] ?? 0) + 1;
  const order = ["failure", "timed_out", "running", "claimed", "queued", "blocked", "cancelled", "success", "skipped"];
  const worst = order.find((s) => mix[s]) ?? "queued";
  const done = ["failure", "timed_out", "cancelled", "success", "skipped"].includes(worst);
  return { status: done ? "completed" : worst, conclusion: done ? worst : "", mix };
}
