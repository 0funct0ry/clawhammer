import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

/**
 * Dialog to register an armored OpenPGP public key for signing commits. POSTs to `/user/gpg_keys`;
 * the server requires the key to carry your account email. Calls `onAdded` on success.
 */
export function AddGpgKeyDialog({ open, onClose, onAdded }: { open: boolean; onClose: () => void; onAdded: () => void }) {
  const [key, setKey] = useState("");
  const [err, setErr] = useState("");
  const add = async () => {
    setErr("");
    try { await api("POST", "/user/gpg_keys", { key }); setKey(""); onAdded(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Dialog open={open} title="Add GPG key" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!key.trim()} onClick={add}>Add GPG key</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="gk-key">Public key</label>
          <textarea id="gk-key" className="input mono" rows={8} value={key} onChange={(e) => setKey(e.target.value)} placeholder="-----BEGIN PGP PUBLIC KEY BLOCK-----" spellCheck={false} />
          <span className="hint">Export it with <code>gpg --armor --export you@example.com</code>.</span></div>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
