import { useEffect, useState } from "react";
import { Button } from "../components/Button";
import { CopyField } from "../components/CopyField";
import { FormError } from "../components/FormError";
import { Dialog } from "../components/ui/Dialog";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { NewRegToken } from "../lib/runners";

/**
 * "New Runner": generates a single-use registration token for a scope (`base` = `/repos/o/r`, `/orgs/acme`, `/user` or ""
 * for the site) and shows the ready-to-paste `clawhammer runner register …` command. The token is displayed only here,
 * once; closing the dialog discards it from the page (the server keeps only its hash). Calls `onCreated` after generating.
 */
export function NewRunnerDialog({ open, base, onClose, onCreated }: { open: boolean; base: string; onClose: () => void; onCreated: () => void }) {
  const [tok, setTok] = useState<NewRegToken | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => { if (open) { setTok(null); setErr(""); } }, [open]);
  const generate = async () => {
    setBusy(true); setErr("");
    try { setTok(await api<NewRegToken>("POST", `${base}/runners/registration_tokens`)); onCreated(); } catch (e) { setErr(errorText(e)); }
    setBusy(false);
  };
  return (
    <Dialog open={open} title="New Runner" onClose={onClose} footer={tok ? <Button variant="pri" onClick={onClose}>Done</Button> : <>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={busy} onClick={generate}>Generate token</Button>
    </>}>
      {!tok ? (
        <p style={{ marginTop: 0 }}>A Runner is another machine or container that runs Jobs. Generate a one-time registration token, then run the command it gives you on that machine. The token is valid for 24 hours and works once.</p>
      ) : (
        <div className="form">
          <p style={{ marginTop: 0 }}>Run this on the machine that should become a Runner. <b>It is shown only once.</b></p>
          <CopyField label="Register command" value={tok.command} />
          <span className="hint">Expires {new Date(tok.expires_at).toLocaleString()}. Then start it with <code>clawhammer runner start</code>.</span>
        </div>
      )}
      <FormError message={err} />
    </Dialog>
  );
}
