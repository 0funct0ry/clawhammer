/** Trajectory types and helpers (M23, SPEC §14.7). */
export type StepKind = "note" | "thought" | "tool_call" | "tool_result" | "command" | "edit" | "test" | "decision";
export interface TrajectoryStep { t: number; kind: StepKind; title: string; data?: Record<string, unknown> }
export interface TrajectorySummary { steps: number; commands: number; test_iterations: number; duration_ms: number }
export interface Trajectory {
  id: string;
  pr_number?: number;
  run_number?: number;
  agent: string;
  client?: string;
  model?: string;
  started_at?: string;
  summary: TrajectorySummary;
  steps?: TrajectoryStep[];
}

export const KIND_GLYPH: Record<StepKind, string> = { note: "N", thought: "T", tool_call: "→", tool_result: "←", command: "$", edit: "±", test: "✓", decision: "D" };

/** "4 m 12 s", "2.3 s" or "180 ms". */
export function formatDuration(ms: number): string {
  if (ms < 1000) return `${Math.round(ms)} ms`;
  const s = ms / 1000;
  if (s < 10) return `${s.toFixed(1)} s`;
  if (s < 60) return `${Math.round(s)} s`;
  const t = Math.round(s);
  return `${Math.floor(t / 60)} m ${t % 60} s`;
}

/** "34 steps, 6 commands, 2 test iterations, 4 m 12 s". */
export function summaryText(s: TrajectorySummary): string {
  return `${s.steps} steps, ${s.commands} commands, ${s.test_iterations} test iterations, ${formatDuration(s.duration_ms)}`;
}

/** Time each step took: until the next step starts (the last one has none). */
export function stepDurations(steps: TrajectoryStep[]): (number | undefined)[] {
  return steps.map((s, i) => (i + 1 < steps.length ? Math.max(0, steps[i + 1].t - s.t) : undefined));
}

/** A step failed when it is a command with a non-zero exit or a test step listing failures. */
export function stepFailed(s: TrajectoryStep): boolean {
  if (s.kind === "command") return typeof s.data?.exit === "number" && s.data.exit !== 0;
  if (s.kind === "test") return Array.isArray(s.data?.failed) && (s.data!.failed as unknown[]).length > 0;
  return false;
}
