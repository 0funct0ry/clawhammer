import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { RepoResponse } from "../lib/repos";
import { useUser } from "../lib/session";
import { useNavigate } from "../router/hooks";

/**
 * "New Repository" dialog: name, description, visibility (private or public; internal needs an
 * Organization, M6) and an optional README. Creates the Repository in your personal account with
 * POST /repos and opens it.
 */
export function NewRepoDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const me = useUser();
  const navigate = useNavigate();
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [vis, setVis] = useState("private");
  const [readme, setReadme] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const create = async () => {
    setErr(""); setBusy(true);
    try {
      const r = await api<RepoResponse>("POST", "/repos", { name, description, visibility: vis, readme });
      toast(`Created ${r.repo.owner}/${r.repo.name}`);
      setName(""); setDescription("");
      onClose();
      navigate(`/${r.repo.owner}/${r.repo.name}`);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title="New Repository" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!name || busy} onClick={create}>Create Repository</Button>
    </>}>
      <div className="form">
        {me && <p className="hint" style={{ margin: 0 }}>Owner: <b>{me.username}</b></p>}
        <div className="field"><label htmlFor="nr-name">Name</label><Input id="nr-name" value={name} onChange={(e) => setName(e.target.value)} placeholder="atlas-api" /></div>
        <div className="field"><label htmlFor="nr-desc">Description</label><Input id="nr-desc" value={description} onChange={(e) => setDescription(e.target.value)} /></div>
        <div className="field"><label>Visibility</label>
          <div className="tier" role="radiogroup" aria-label="Visibility">
            {["private", "public"].map((v) => <button key={v} role="radio" aria-checked={vis === v} className={vis === v ? "on" : ""} onClick={() => setVis(v)}>{v}</button>)}
          </div>
        </div>
        <label style={{ display: "flex", gap: 8, alignItems: "center" }}><input type="checkbox" checked={readme} onChange={(e) => setReadme(e.target.checked)} />Initialise with a README</label>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
