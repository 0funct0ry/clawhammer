import { useState } from "react";
import { api } from "../../lib/api";
import { repoApi } from "../../lib/browse";
import { errorText } from "../../lib/errorText";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { Textarea } from "../ui/Textarea";

export interface RepoDetails { description: string; website: string; topics: string[] }

/**
 * "Edit repository details" dialog: description, website and topics (comma or space separated, lower-cased by the server).
 * PATCHes /repos/{o}/{r}; admin-only on the server, so a refusal is shown inline. `onSaved` receives the saved values.
 */
export function EditRepoDetailsDialog({ owner, repo, initial, open, onClose, onSaved }: { owner: string; repo: string; initial: RepoDetails; open: boolean; onClose: () => void; onSaved: (d: RepoDetails) => void }) {
  const [description, setDescription] = useState(initial.description);
  const [website, setWebsite] = useState(initial.website);
  const [topics, setTopics] = useState(initial.topics.join(" "));
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const submit = async () => {
    const list = topics.split(/[\s,]+/).filter(Boolean);
    setBusy(true); setErr("");
    try {
      await api("PATCH", repoApi(owner, repo), { description, website, topics: list });
      onSaved({ description: description.trim(), website: website.trim(), topics: [...new Set(list.map((t) => t.toLowerCase()))].sort() });
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title="Edit repository details" onClose={onClose}
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button loading={busy} onClick={submit}>Save changes</Button></>}>
      <div className="grid gap-3">
        <Field label="Description"><Textarea rows={3} value={description} onChange={(e) => setDescription(e.target.value)} /></Field>
        <Field label="Website"><Input type="url" placeholder="https://" value={website} onChange={(e) => setWebsite(e.target.value)} /></Field>
        <Field label="Topics" help="Separate with spaces or commas, up to 20"><Input value={topics} onChange={(e) => setTopics(e.target.value)} /></Field>
        {err && <p role="alert" className="m-0 text-[13px] text-destructive">{err}</p>}
      </div>
    </Dialog>
  );
}
