import { useState } from "react";
import { api } from "../../lib/api";
import { repoApi } from "../../lib/browse";
import { errorText } from "../../lib/errorText";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";

/**
 * "New branch" dialog: a branch name and the ref it starts from (the default branch unless changed).
 * POSTs /repos/{o}/{r}/branches, shows the server's error inline (for example a protected name) and calls `onCreated`.
 */
export function NewBranchDialog({ owner, repo, from, open, onClose, onCreated }: { owner: string; repo: string; from: string; open: boolean; onClose: () => void; onCreated: (name: string) => void }) {
  const [name, setName] = useState("");
  const [src, setSrc] = useState(from);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const submit = async () => {
    setBusy(true); setErr("");
    try { await api("POST", `${repoApi(owner, repo)}/branches`, { name: name.trim(), from: src.trim() }); setName(""); onCreated(name.trim()); }
    catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title="New branch" onClose={onClose}
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button loading={busy} disabled={!name.trim()} onClick={submit}>Create branch</Button></>}>
      <div className="grid gap-3">
        <Field label="Branch name"><Input value={name} onChange={(e) => setName(e.target.value)} autoFocus placeholder="feature/my-change" /></Field>
        <Field label="Source" help="A branch, tag or commit"><Input value={src} onChange={(e) => setSrc(e.target.value)} /></Field>
        {err && <p role="alert" className="m-0 text-[13px] text-destructive">{err}</p>}
      </div>
    </Dialog>
  );
}
