import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { SshKey } from "../lib/repos";

/**
 * Dialog to register an SSH public key. `path` is the endpoint to POST to (`/user/keys` for a
 * User key, `/repos/{owner}/{repo}/deploy_keys` for a deploy key). With `deploy`, a checkbox
 * offers write access; deploy keys are read-only unless it is ticked. The title is optional
 * (the key's comment is used). Calls `onAdded` with the stored key.
 */
export function AddSshKeyDialog({ open, path, deploy = false, onClose, onAdded }: { open: boolean; path: string; deploy?: boolean; onClose: () => void; onAdded: (k: SshKey) => void }) {
  const [title, setTitle] = useState("");
  const [key, setKey] = useState("");
  const [write, setWrite] = useState(false);
  const [err, setErr] = useState("");
  const add = async () => {
    setErr("");
    try {
      const body: Record<string, unknown> = { title, key };
      if (deploy) body.read_only = !write;
      const r = await api<{ key: SshKey }>("POST", path, body);
      setTitle(""); setKey(""); setWrite(false);
      onAdded(r.key);
    } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Dialog open={open} title={deploy ? "Add deploy key" : "Add SSH key"} onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!key.trim()} onClick={add}>{deploy ? "Add deploy key" : "Add SSH key"}</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="sk-title">Title</label><Input id="sk-title" value={title} onChange={(e) => setTitle(e.target.value)} placeholder={deploy ? "CI server" : "laptop"} /></div>
        <div className="field"><label htmlFor="sk-key">Key</label>
          <textarea id="sk-key" className="input mono" rows={5} value={key} onChange={(e) => setKey(e.target.value)} placeholder="ssh-ed25519 AAAA… you@host" spellCheck={false} />
          <span className="hint">Paste the content of your <code>.pub</code> file: ed25519, ecdsa, or rsa with at least 3072 bits.</span></div>
        {deploy && (
          <label style={{ display: "flex", gap: 8, alignItems: "center" }}>
            <input type="checkbox" checked={write} onChange={(e) => setWrite(e.target.checked)} aria-label="Allow write access" />
            Allow write access <span className="hint">(read-only by default)</span>
          </label>
        )}
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
