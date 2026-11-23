import { useState } from "react";
import type { ReviewState } from "../lib/reviews";
import { Button } from "./Button";
import { Dialog } from "./Dialog";
import { MarkdownEditor } from "./MarkdownEditor";

type Verdict = Exclude<ReviewState, "pending" | "dismissed">;

/**
 * "Finish your review" dialog: a Markdown summary and the verdict (Comment, Approve, Request changes).
 * Approve and Request changes are disabled for the author of the Pull Request (`own`). Shows how many
 * pending comments will be published; `onSubmit` receives the verdict and summary and may reject to keep the dialog open.
 */
export function ReviewSummaryDialog({ open, owner, repo, pending, own, onClose, onSubmit }: {
  open: boolean; owner: string; repo: string; pending: number; own: boolean; onClose: () => void; onSubmit: (state: Verdict, body: string) => Promise<void>;
}) {
  const [state, setState] = useState<Verdict>("commented");
  const [body, setBody] = useState("");
  const [busy, setBusy] = useState(false);
  const opts: { id: Verdict; label: string; hint: string; needsOthers: boolean }[] = [
    { id: "commented", label: "Comment", hint: "Submit general feedback without an explicit approval.", needsOthers: false },
    { id: "approved", label: "Approve", hint: "Submit feedback and approve merging these changes.", needsOthers: true },
    { id: "changes_requested", label: "Request changes", hint: "Submit feedback that must be addressed before merging.", needsOthers: true },
  ];
  const submit = async () => {
    setBusy(true);
    try { await onSubmit(state, body); setBody(""); setState("commented"); } finally { setBusy(false); }
  };
  const blocked = (state === "commented" && !body.trim() && pending === 0) || (state === "changes_requested" && !body.trim() && pending === 0);
  return (
    <Dialog open={open} title="Finish your review" onClose={onClose}
      footer={<><Button onClick={onClose}>Cancel</Button><Button variant="pri" disabled={busy || blocked} onClick={() => void submit()}>Submit review</Button></>}>
      <p className="hint">{pending} pending comment{pending === 1 ? "" : "s"} will be published.</p>
      <MarkdownEditor label="Review summary" value={body} onChange={setBody} owner={owner} repo={repo} rows={4} placeholder="Leave a summary (optional)" />
      <fieldset style={{ border: 0, padding: 0, marginTop: 10 }}>
        <legend className="hint">Verdict</legend>
        {opts.map((o) => (
          <label key={o.id} style={{ display: "block", margin: "6px 0", opacity: own && o.needsOthers ? 0.5 : 1 }}>
            <input type="radio" name="verdict" checked={state === o.id} disabled={own && o.needsOthers} onChange={() => setState(o.id)} /> <b>{o.label}</b>
            <div className="hint" style={{ marginLeft: 22 }}>{o.hint}{own && o.needsOthers ? " You cannot do this on your own Pull Request." : ""}</div>
          </label>
        ))}
      </fieldset>
    </Dialog>
  );
}
