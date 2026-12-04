import { useState } from "react";
import { api } from "../../lib/api";
import { errorText } from "../../lib/errorText";
import { releasesApi, tagApi } from "../../lib/releases";
import { Button } from "../ui/Button";
import { Checkbox } from "../ui/Checkbox";
import { Dialog } from "../ui/Dialog";

/**
 * Confirm dialog for deleting a Release. The "Also delete the tag" box (off by default) adds `delete_tag=true`; a protected
 * tag refuses with an inline error and the dialog stays open. `tag` null = closed.
 */
export function DeleteReleaseDialog({ owner, repo, tag, onClose, onDeleted }: { owner: string; repo: string; tag: string | null; onClose: () => void; onDeleted: () => void }) {
  const [alsoTag, setAlsoTag] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  if (tag === null) return null;
  const submit = async () => {
    setBusy(true); setErr("");
    try { await api("DELETE", `${releasesApi(owner, repo)}/${tagApi(tag)}${alsoTag ? "?delete_tag=true" : ""}`); onDeleted(); }
    catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open title={`Delete the Release ${tag}?`} description="The Release and its assets are removed. Source archives are generated from the tag and stay available while it exists." onClose={onClose}
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button variant="destructive" loading={busy} onClick={submit}>Delete Release</Button></>}>
      <Checkbox label="Also delete the tag" checked={alsoTag} onChange={(e) => setAlsoTag(e.target.checked)} />
      {err && <p role="alert" className="m-0 mt-2 text-[13px] text-destructive">{err}</p>}
    </Dialog>
  );
}
