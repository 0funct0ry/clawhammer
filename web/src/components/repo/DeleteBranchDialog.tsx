import { useState } from "react";
import { api } from "../../lib/api";
import { repoApi } from "../../lib/browse";
import { errorText } from "../../lib/errorText";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";

/**
 * Confirm dialog for deleting a branch. DELETEs /repos/{o}/{r}/branches/{branch}; the branch can be restored for
 * 30 days. A protection rule refusal (HTTP 403) is shown inline and the dialog stays open. `branch` null = closed.
 */
export function DeleteBranchDialog({ owner, repo, branch, onClose, onDeleted }: { owner: string; repo: string; branch: string | null; onClose: () => void; onDeleted: () => void }) {
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  if (branch === null) return null;
  const submit = async () => {
    setBusy(true); setErr("");
    try { await api("DELETE", `${repoApi(owner, repo)}/branches/${branch}`); onDeleted(); }
    catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open title={`Delete ${branch}?`} description="You can restore this branch for the next 30 days." onClose={onClose}
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="destructive" loading={busy} onClick={submit}>Delete branch</Button></>}>
      {err && <p role="alert" className="m-0 text-[13px] text-destructive">{err}</p>}
    </Dialog>
  );
}
