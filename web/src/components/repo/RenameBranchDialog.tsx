import { useState } from "react";
import { api } from "../../lib/api";
import { repoApi } from "../../lib/browse";
import { errorText } from "../../lib/errorText";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";

/**
 * "Rename branch" dialog. PATCHes /repos/{o}/{r}/branches/{branch}; open Pull Requests follow the new name server-side.
 * `branch` is null while the dialog is closed. Errors (name taken, protected) show inline.
 */
export function RenameBranchDialog({ owner, repo, branch, onClose, onRenamed }: { owner: string; repo: string; branch: string | null; onClose: () => void; onRenamed: () => void }) {
  const [name, setName] = useState(branch ?? "");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  if (branch === null) return null;
  const submit = async () => {
    setBusy(true); setErr("");
    try { await api("PATCH", `${repoApi(owner, repo)}/branches/${branch}`, { name: name.trim() }); onRenamed(); }
    catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open title={`Rename ${branch}`} description="Open Pull Requests follow the new name." onClose={onClose}
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button loading={busy} disabled={!name.trim() || name.trim() === branch} onClick={submit}>Rename</Button></>}>
      <div className="grid gap-3">
        <Field label="New name"><Input value={name} onChange={(e) => setName(e.target.value)} autoFocus /></Field>
        {err && <p role="alert" className="m-0 text-[13px] text-destructive">{err}</p>}
      </div>
    </Dialog>
  );
}
