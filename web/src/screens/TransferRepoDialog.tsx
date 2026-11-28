import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { requestTransfer } from "../lib/lifecycle";
import { useUser } from "../lib/session";
import { Checkbox } from "../components/ui/Checkbox";
import { errorText } from "../lib/errorText";
import type { RepoResponse } from "../lib/repos";
import { useNavigate } from "../router/hooks";

/**
 * Transfer or rename a Repository. Props: `open`, `owner`, `repo`, `onClose`. The new owner (a user or Organization slug) and an
 * optional new name file a transfer request (POST /repos/{o}/{r}/transfer): nothing moves until the target accepts it, so the dialog
 * confirms that the request was sent. Site administrators get a "Move immediately" checkbox. Leaving the owner empty just renames
 * via POST …/rename. The old URL keeps redirecting 90 days.
 */
export function TransferRepoDialog({ open, owner, repo, onClose }: { open: boolean; owner: string; repo: string; onClose: () => void }) {
  const navigate = useNavigate();
  const user = useUser();
  const [force, setForce] = useState(false);
  const [to, setTo] = useState("");
  const [name, setName] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const go = async () => {
    setErr(""); setBusy(true);
    try {
      if (to) {
        const r = await requestTransfer(owner, repo, { owner: to, name, force });
        onClose();
        if (r.transfer) { toast(`Transfer to ${to} requested; they must accept it`); return; }
        const moved = (r as unknown as RepoResponse).repo;
        toast(`Moved to ${moved.owner}/${moved.name}`);
        navigate(`/${moved.owner}/${moved.name}/settings`);
        return;
      }
      const r = await api<RepoResponse>("POST", `/repos/${owner}/${repo}/rename`, { name });
      toast(`Renamed to ${r.repo.name}`);
      onClose();
      navigate(`/${r.repo.owner}/${r.repo.name}/settings`);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title="Transfer or rename" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={(!to && !name) || busy} onClick={go}>{to ? "Request transfer" : "Rename"}</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="tr-owner">New owner</label><Input id="tr-owner" value={to} onChange={(e) => setTo(e.target.value.toLowerCase())} placeholder="a user or Organization (optional)" /></div>
        <div className="field"><label htmlFor="tr-name">New name</label><Input id="tr-name" value={name} onChange={(e) => setName(e.target.value)} placeholder={repo} /></div>
        {to && user?.is_site_admin && <Checkbox id="tr-force" label="Move immediately, without acceptance (site administrator)" checked={force} onChange={(e) => setForce(e.target.checked)} />}
        <p className="hint">The new owner must accept the transfer within 7 days. Existing clone URLs and links keep working for 90 days. Collaborator and Team grants are cleared when the owner changes.</p>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
