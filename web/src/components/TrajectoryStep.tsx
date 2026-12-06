import { Link } from "../router/Link";
import { KIND_GLYPH, formatDuration, stepFailed, type TrajectoryStep as Step } from "../lib/trajectories";

/**
 * One row of the Trajectory timeline: offset, kind glyph, title and duration (time until the next step). Clicking toggles
 * the body (the step's data as JSON; `thought` steps stay collapsed by default and show only their kind until opened).
 * An `edit` step links to its file in the diff (`filesHref#file-path`); a `command` step with `data.run` links to that Run.
 */
export function TrajectoryStep({ step, duration, open, onToggle, filesHref, runHref }: { step: Step; duration?: number; open: boolean; onToggle: () => void; filesHref?: string; runHref?: (n: number) => string }) {
  const path = typeof step.data?.path === "string" ? step.data.path : "";
  const run = typeof step.data?.run === "number" ? step.data.run : 0;
  const failed = stepFailed(step);
  const hidden = step.kind === "thought" && !open;
  return (
    <div className={`stepx${open ? " open" : ""}`} data-kind={step.kind}>
      <span className="tt">{formatDuration(step.t)}</span>
      <span className={`kd ${step.kind}${failed ? " f" : ""}`} aria-hidden>{KIND_GLYPH[step.kind]}</span>
      <div>
        <button type="button" className="linklike" aria-expanded={open} onClick={onToggle}>{hidden ? "Thought (collapsed)" : step.title}</button>
        {step.kind === "edit" && path && filesHref && <> <Link to={`${filesHref}#file-${path}`}>View diff</Link></>}
        {step.kind === "command" && run > 0 && runHref && <> <Link to={runHref(run)}>Run #{run}</Link></>}
        <div className="body">{step.kind === "thought" ? step.title : JSON.stringify(step.data ?? {}, null, 2)}</div>
      </div>
      <span className="hint">{duration !== undefined ? formatDuration(duration) : ""}</span>
    </div>
  );
}
