import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { RepoResponse } from "../lib/repos";
import { useNavigate } from "../router/hooks";

/**
 * Transfer or rename a Repository. Props: `open`, `owner`, `repo`, `onClose`. The new owner (a
 * user or Organization slug) and an optional new name are sent to POST /repos/{o}/{r}/transfer;
 * leaving the owner empty just renames via POST …/rename. The old URL keeps redirecting 90 days.
 */
export function TransferRepoDialog({ open, owner, repo, onClose }: { open: boolean; owner: string; repo: string; onClose: () => void }) {
  const navigate = useNavigate();
  const [to, setTo] = useState("");
  const [name, setName] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const go = async () => {
    setErr(""); setBusy(true);
    try {
      const r = to
        ? await api<RepoResponse>("POST", `/repos/${owner}/${repo}/transfer`, { owner: to, name })
        : await api<RepoResponse>("POST", `/repos/${owner}/${repo}/rename`, { name });
      toast(`Moved to ${r.repo.owner}/${r.repo.name}`);
      onClose();
      navigate(`/${r.repo.owner}/${r.repo.name}/settings`);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title="Transfer or rename" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={(!to && !name) || busy} onClick={go}>{to ? "Transfer" : "Rename"}</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="tr-owner">New owner</label><Input id="tr-owner" value={to} onChange={(e) => setTo(e.target.value.toLowerCase())} placeholder="a user or Organization (optional)" /></div>
        <div className="field"><label htmlFor="tr-name">New name</label><Input id="tr-name" value={name} onChange={(e) => setName(e.target.value)} placeholder={repo} /></div>
        <p className="hint">Existing clone URLs and links keep working for 90 days. Collaborator and Team grants are cleared when the owner changes.</p>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
