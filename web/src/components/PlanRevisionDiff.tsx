import { diffPlans, type PlanDoc } from "../lib/plans";

/**
 * "What changed" between two revisions of a Plan: files added, removed or changed (by change kind or reason),
 * plus the summary, approach and estimated-lines changes. Renders "No changes" when the revisions are equal.
 */
export function PlanRevisionDiff({ from, to, fromRevision, toRevision }: { from: PlanDoc; to: PlanDoc; fromRevision: number; toRevision: number }) {
  const d = diffPlans(from, to);
  const none = !d.added.length && !d.removed.length && !d.changed.length && !d.summaryChanged && !d.approachChanged && d.linesDelta === 0;
  return (
    <div className="grid gap-1 text-[12.5px]" role="group" aria-label={`Changes from r${fromRevision} to r${toRevision}`}>
      <b>r{fromRevision} → r{toRevision}</b>
      {none && <span className="hint">No changes</span>}
      {d.added.map((p) => <div key={`a${p}`}><span className="chg add">added</span> <code>{p}</code></div>)}
      {d.removed.map((p) => <div key={`r${p}`}><span className="chg delete">removed</span> <code>{p}</code></div>)}
      {d.changed.map((p) => <div key={`c${p}`}><span className="chg modify">changed</span> <code>{p}</code></div>)}
      {d.summaryChanged && <div>Summary reworded</div>}
      {d.approachChanged && <div>Approach rewritten</div>}
      {d.linesDelta !== 0 && <div>Estimated lines {d.linesDelta > 0 ? "+" : ""}{d.linesDelta}</div>}
    </div>
  );
}
