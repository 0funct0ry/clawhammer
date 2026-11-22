import { useState } from "react";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

const HINT: Record<string, string> = {
  private: "Only people with a grant, Team members and owners can see it.",
  internal: "Any signed-in User of this instance can read it. Agents are not included unless granted.",
  public: "Anyone on the internet can read and clone it.",
};

/**
 * Confirmation dialog for changing a Repository's visibility. Props: `open`, `owner`, `repo`,
 * `current` visibility, `onClose`, `onChanged(newVisibility)`. Choosing a different visibility
 * and confirming sends PATCH /repos/{owner}/{repo}; the server's refusal is shown inline.
 */
export function VisibilityDialog({ open, owner, repo, current, onClose, onChanged }: { open: boolean; owner: string; repo: string; current: string; onClose: () => void; onChanged: (v: string) => void }) {
  const [vis, setVis] = useState(current);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const apply = async () => {
    setErr(""); setBusy(true);
    try { await api("PATCH", `/repos/${owner}/${repo}`, { visibility: vis }); toast(`${owner}/${repo} is now ${vis}`); onChanged(vis); onClose(); } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title="Change visibility" onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button variant="pri" disabled={vis === current || busy} onClick={apply}>Make {vis}</Button>
    </>}>
      <div className="form">
        <div className="tier" role="radiogroup" aria-label="Visibility">
          {["private", "internal", "public"].map((v) => <button key={v} role="radio" aria-checked={vis === v} className={vis === v ? "on" : ""} onClick={() => setVis(v)}>{v}</button>)}
        </div>
        <p className="hint">{HINT[vis]}</p>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
