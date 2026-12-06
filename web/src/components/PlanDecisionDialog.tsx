import { useState } from "react";
import type { PlanDecision } from "../lib/plans";
import { Button } from "./Button";
import { Dialog } from "./Dialog";
import { Textarea } from "./ui/Textarea";

const TEXT: Record<PlanDecision, { title: string; verb: string }> = {
  approve: { title: "Approve Plan", verb: "Approve" },
  request_changes: { title: "Request changes to Plan", verb: "Request changes" },
  reject: { title: "Reject Plan", verb: "Reject" },
};

/**
 * Modal to record a decision on a Plan revision with an optional note (required for "Request changes"). `onSubmit` returns
 * a promise; a rejection message is shown inline and keeps the dialog open. Renders nothing while `decision` is null.
 */
export function PlanDecisionDialog({ decision, revision, onClose, onSubmit }: { decision: PlanDecision | null; revision: number; onClose: () => void; onSubmit: (note: string) => Promise<void> }) {
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  if (!decision) return null;
  const t = TEXT[decision];
  const need = decision === "request_changes" && !note.trim();
  const go = async () => {
    setBusy(true);
    setErr("");
    try { await onSubmit(note.trim()); setNote(""); onClose(); } catch (e) { setErr(e instanceof Error ? e.message : "Could not record the decision."); } finally { setBusy(false); }
  };
  return (
    <Dialog open title={t.title} onClose={onClose} footer={<><Button onClick={onClose}>Cancel</Button><Button variant={decision === "approve" ? "ok" : "pri"} disabled={busy || need} onClick={go}>{t.verb}</Button></>}>
      <p>This decision applies to revision r{revision}. The Agent is told through its Plan resource subscription.</p>
      <Textarea aria-label="Decision note" placeholder={decision === "request_changes" ? "What should change?" : "Optional note"} value={note} onChange={(e) => setNote(e.target.value)} />
      {err && <p role="alert" className="text-destructive">{err}</p>}
    </Dialog>
  );
}
