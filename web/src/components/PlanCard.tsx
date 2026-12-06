import { useState } from "react";
import { Icon } from "../icons/Icon";
import { statusLabel, type Plan, type PlanDecision } from "../lib/plans";
import { Button } from "./Button";
import { Chip } from "./Chip";
import { PlanRevisionDiff } from "./PlanRevisionDiff";

const TONE = { proposed: "violet", approved: "ok", changes_requested: "straw", rejected: "err", superseded: "ghost" } as const;

/**
 * One Plan revision as a card: violet header with the status chip ("Approved by policy" for auto-approvals), summary and
 * approach, the file list with change kinds, Tests / Risks / Out of scope / Estimated key-values, the decision note, and a
 * footer explaining the `plan.scope` gate. `prev` (the previous revision) enables "Compare with rN". Decision buttons
 * (Approve, Request changes, Reject) appear only when `onDecide` is given and the revision is still proposed.
 */
export function PlanCard({ plan, prev, onDecide }: { plan: Plan; prev?: Plan; onDecide?: (d: PlanDecision) => void }) {
  const [diff, setDiff] = useState(false);
  const d = plan.doc;
  return (
    <section className="plan" aria-label={`Plan r${plan.revision}`}>
      <div className="hd"><Icon name="plan" />Plan r{plan.revision} by @{plan.author}<Chip tone={TONE[plan.status]} style={{ marginLeft: "auto" }}>{statusLabel(plan)}</Chip></div>
      <div className="bd">
        <p style={{ margin: "0 0 8px", fontWeight: 600 }}>{d.summary}</p>
        {d.approach && <p style={{ margin: "0 0 10px", color: "var(--muted-foreground)" }}>{d.approach}</p>}
        <div className="files">{d.files.map((f) => <div key={f.path}><span className={`chg ${f.change}`}>{f.change}</span><code>{f.path}</code><span className="hint">{f.reason}</span></div>)}</div>
        <dl className="kv" style={{ marginTop: 10 }}>
          {(d.tests?.strategy || d.tests?.commands?.length) && <><dt>Tests</dt><dd>{d.tests?.strategy}{d.tests?.commands?.map((c) => <code key={c} style={{ marginLeft: 6 }}>{c}</code>)}</dd></>}
          {!!d.risks?.length && <><dt>Risks</dt><dd>{d.risks.join("; ")}</dd></>}
          {!!d.out_of_scope?.length && <><dt>Out of scope</dt><dd>{d.out_of_scope.join("; ")}</dd></>}
          {!!d.estimated_changed_lines && <><dt>Estimated</dt><dd>~{d.estimated_changed_lines} changed lines</dd></>}
        </dl>
        {plan.decision_note && <p role="note" style={{ margin: "10px 0 0" }}><b>@{plan.decided_by}:</b> {plan.decision_note}</p>}
        {diff && prev && <div style={{ marginTop: 10 }}><PlanRevisionDiff from={prev.doc} to={plan.doc} fromRevision={prev.revision} toRevision={plan.revision} /></div>}
      </div>
      <div className="act">
        <span className="hint">Pushes outside these {d.files.length} file{d.files.length === 1 ? "" : "s"} (plus test files) are refused with <code>plan.scope</code>.</span>
        <span style={{ flex: 1 }} />
        {prev && <Button sm aria-pressed={diff} onClick={() => setDiff((v) => !v)}>Compare with r{prev.revision}</Button>}
        {onDecide && plan.status === "proposed" && <>
          <Button sm onClick={() => onDecide("reject")}>Reject</Button>
          <Button sm onClick={() => onDecide("request_changes")}>Request changes</Button>
          <Button sm variant="ok" onClick={() => onDecide("approve")}>Approve</Button>
        </>}
      </div>
    </section>
  );
}
