import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";

/** "New Repository" dialog (mock): name, description and a visibility segmented control. Creating only raises a toast in M1. */
export function NewRepoDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [name, setName] = useState("");
  const [vis, setVis] = useState("private");
  return (
    <Dialog open={open} title="New Repository" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={!name} onClick={() => { toast(`Would create northwind/${name} (${vis})`); onClose(); }}>Create Repository</Button>
    </>}>
      <div className="form">
        <div className="field"><label htmlFor="nr-name">Name</label><Input id="nr-name" value={name} onChange={(e) => setName(e.target.value)} placeholder="atlas-api" /></div>
        <div className="field"><label htmlFor="nr-desc">Description</label><Input id="nr-desc" /></div>
        <div className="field"><label>Visibility</label>
          <div className="tier" role="radiogroup" aria-label="Visibility">
            {["private", "internal", "public"].map((v) => <button key={v} role="radio" aria-checked={vis === v} className={vis === v ? "on" : ""} onClick={() => setVis(v)}>{v}</button>)}
          </div>
        </div>
      </div>
    </Dialog>
  );
}
