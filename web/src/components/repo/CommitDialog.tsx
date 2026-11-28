import { useEffect, useState } from "react";
import { Button } from "../Button";
import { FormError } from "../FormError";
import { Input } from "../Input";
import { Alert } from "../ui/Alert";
import { Checkbox } from "../ui/Checkbox";
import { Dialog } from "../ui/Dialog";
import { RadioCard } from "../ui/RadioCard";
import { Textarea } from "../ui/Textarea";
import type { CommitForm } from "../../lib/lifecycle";

export interface DirectPreview { direct_allowed: boolean; rule?: string; reason?: string; can_write: boolean; archived: boolean }

/**
 * Commit dialog of the web editor, after the mockup: message and description, then either "Commit directly to the {branch} branch"
 * or "Create a new branch and start a Pull Request" (with a suggested, editable branch name), plus a sign-off checkbox. The direct option is
 * disabled, with the protection rule shown, when `preview.direct_allowed` is false, so the refusal is visible before the user types.
 * `onSubmit` receives the CommitForm and may reject; its message is shown in the dialog. Props: `title`, `confirmLabel`, `defaultMessage`,
 * `branch`, `suggestedBranch`, `preview`.
 */
export function CommitDialog({ open, title = "Commit changes", confirmLabel = "Commit changes", defaultMessage, branch, suggestedBranch, preview, onClose, onSubmit }: {
  open: boolean; title?: string; confirmLabel?: string; defaultMessage: string; branch: string; suggestedBranch: string; preview?: DirectPreview;
  onClose: () => void; onSubmit: (f: CommitForm) => Promise<void>;
}) {
  const direct = preview ? preview.direct_allowed : true;
  const [message, setMessage] = useState(defaultMessage);
  const [desc, setDesc] = useState("");
  const [mode, setMode] = useState<"direct" | "branch">(direct ? "direct" : "branch");
  const [name, setName] = useState(suggestedBranch);
  const [signoff, setSignoff] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => { if (open) { setMessage(defaultMessage); setMode(direct ? "direct" : "branch"); setErr(""); } }, [open, defaultMessage, direct]);
  const go = async () => {
    setErr(""); setBusy(true);
    try {
      await onSubmit({ message: desc.trim() ? `${message.trim()}\n\n${desc.trim()}` : message.trim(), branch, new_branch: mode === "branch" ? name : undefined, signoff });
    } catch (e) { setErr(e instanceof Error ? e.message : "Could not commit"); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title={title} description={`Commits go to ${branch}, or open a Pull Request from a new branch.`} onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={busy || !message.trim() || (mode === "branch" && !name.trim())} onClick={go}>{confirmLabel}</Button>
    </>}>
      <div className="grid gap-3">
        <div className="grid gap-1"><label htmlFor="cd-msg" className="text-xs font-medium">Commit message</label><Input id="cd-msg" value={message} onChange={(e) => setMessage(e.target.value)} /></div>
        <div className="grid gap-1"><label htmlFor="cd-desc" className="text-xs font-medium">Extended description</label><Textarea id="cd-desc" value={desc} onChange={(e) => setDesc(e.target.value)} placeholder="Optional" /></div>
        <RadioCard name="cd-mode" value="direct" checked={mode === "direct"} onChange={() => direct && setMode("direct")} title={`Commit directly to the ${branch} branch`}
          description={direct ? undefined : `${branch} is protected: this will be refused with ${preview?.rule ?? "a protection rule"}.`} />
        <RadioCard name="cd-mode" value="branch" checked={mode === "branch"} onChange={() => setMode("branch")} title="Create a new branch and start a Pull Request"
          description={mode === "branch" ? undefined : `Suggested name: ${suggestedBranch}`} />
        {mode === "branch" && <div className="grid gap-1"><label htmlFor="cd-branch" className="text-xs font-medium">New branch name</label><Input id="cd-branch" value={name} onChange={(e) => setName(e.target.value)} /></div>}
        {!direct && preview?.reason && <Alert variant="warning">{preview.reason}</Alert>}
        <Checkbox id="cd-sign" label="Add a Signed-off-by line" checked={signoff} onChange={(e) => setSignoff(e.target.checked)} />
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
