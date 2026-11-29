import { StatusIcon } from "../StatusIcon";
import { stateLabel } from "../../lib/runs";

const MAP = { success: "ok", failure: "err", timed_out: "warn", running: "run", claimed: "run", queued: "q", blocked: "q", cancelled: "skip", skipped: "skip" } as const;

/**
 * Glyph for a Run or Job state: queued and blocked (pending ring), running (spinner), success, failure, timed_out (warning),
 * cancelled and skipped (muted). Pass the raw `status` and `conclusion`; a completed state shows its conclusion. The state is also
 * the accessible name, so the icon is not colour-only.
 */
export function RunStatusIcon({ status, conclusion = "" }: { status: string; conclusion?: string }) {
  const s = stateLabel(status, conclusion);
  const label = s.replace("_", " ");
  return <span role="img" aria-label={label} title={label} className="inline-flex align-middle"><StatusIcon s={MAP[s as keyof typeof MAP] ?? "q"} /></span>;
}
