import { statusIcon } from "../../lib/pipelines";
import { StatusIcon } from "../StatusIcon";
import { Link } from "../../router/Link";

/**
 * Rolled-up commit status as a glyph (green tick, red cross, pending ring). Renders nothing when the commit has no status.
 * With `to` it links to the status target (for the Pipeline check, the Pipelines page at that commit); `title` is the tooltip.
 * Run states from M13 reuse this component.
 */
export function CommitStatusIcon({ state, title, to }: { state?: string; title?: string; to?: string }) {
  const s = statusIcon(state);
  if (!s) return null;
  const label = title ?? (s === "ok" ? "Checks passed" : s === "err" ? "Checks failed" : "Checks pending");
  const icon = <span title={label} className="inline-flex align-middle"><StatusIcon s={s} /></span>;
  return to ? <Link to={to} aria-label={label}>{icon}</Link> : icon;
}
