import { useState } from "react";
import { api } from "../../lib/api";
import { errorText } from "../../lib/errorText";
import { releasesApi } from "../../lib/releases";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";

/**
 * "Generate release notes" dialog: asks for the previous tag (empty = the closest earlier tag) and POSTs
 * /releases/generate-notes for `tag` and `target`. Calls `onGenerated(body, title)`; the caller decides whether to
 * replace existing notes. A truncated result is flagged inline.
 */
export function GenerateNotesDialog({ owner, repo, tag, target, open, onClose, onGenerated }: { owner: string; repo: string; tag: string; target: string; open: boolean; onClose: () => void; onGenerated: (body: string, title: string) => void }) {
  const [prev, setPrev] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const submit = async () => {
    setBusy(true); setErr("");
    try {
      const r = await api<{ title: string; body: string; truncated: boolean }>("POST", `${releasesApi(owner, repo)}/generate-notes`, { tag, target, previous_tag: prev });
      onGenerated(r.body, r.title);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title="Generate release notes" description="Groups the merged Pull Requests since the previous tag by label." onClose={onClose}
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button loading={busy} disabled={!tag} onClick={submit}>Generate</Button></>}>
      <Field label="Previous tag" help="Leave empty to use the closest earlier tag."><Input value={prev} onChange={(e) => setPrev(e.target.value)} placeholder="v1.0.0" /></Field>
      {err && <p role="alert" className="m-0 mt-2 text-[13px] text-destructive">{err}</p>}
    </Dialog>
  );
}
