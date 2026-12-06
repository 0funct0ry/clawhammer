import { summaryText, type TrajectorySummary } from "../lib/trajectories";
import { Chip } from "./Chip";

/** PR header chip with the Trajectory summary, e.g. "34 steps, 6 commands, 2 test iterations, 4 m 12 s". */
export function TrajectorySummaryChip({ summary }: { summary: TrajectorySummary }) {
  return <Chip tone="violet" title="Agent Trajectory">{summaryText(summary)}</Chip>;
}
