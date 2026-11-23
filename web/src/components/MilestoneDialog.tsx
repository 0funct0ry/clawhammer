import { useEffect, useState } from "react";
import { MarkdownEditor } from "./MarkdownEditor";
import { Button } from "./ui/Button";
import { Dialog } from "./ui/Dialog";
import { Field } from "./ui/Field";
import { Input } from "./ui/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { issuesApi, type Milestone } from "../lib/issues";

/**
 * Create or edit a Milestone: title, optional due date and a MarkdownEditor description.
 * Pass `milestone` to edit (PATCH by title), omit to create (POST). Calls `onSaved` after the server accepts; errors show inline.
 */
export function MilestoneDialog({ open, owner, repo, milestone, onClose, onSaved }: { open: boolean; owner: string; repo: string; milestone?: Milestone; onClose: () => void; onSaved: () => void }) {
  const [title, setTitle] = useState("");
  const [due, setDue] = useState("");
  const [desc, setDesc] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (!open) return;
    setTitle(milestone?.title ?? ""); setDesc(milestone?.description ?? ""); setDue(milestone?.due_on?.slice(0, 10) ?? ""); setErr("");
  }, [open, milestone]);
  const save = async () => {
    if (!title.trim()) { setErr("A title is required."); return; }
    setBusy(true); setErr("");
    const body = { title: title.trim(), description: desc, due_on: due ? `${due}T00:00:00Z` : null };
    const base = `${issuesApi(owner, repo)}/milestones`;
    try {
      if (milestone) await api("PATCH", `${base}/${encodeURIComponent(milestone.title)}`, body); else await api("POST", base, body);
      onSaved();
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <Dialog open={open} title={milestone ? "Edit Milestone" : "New Milestone"} onClose={onClose}
      footer={<><Button variant="outline" onClick={onClose}>Cancel</Button><Button disabled={busy} onClick={save}>{milestone ? "Save changes" : "Create Milestone"}</Button></>}>
      <div className="grid gap-3">
        <Field label="Title" error={err}><Input value={title} onChange={(e) => setTitle(e.target.value)} autoFocus /></Field>
        <Field label="Due date"><Input type="date" value={due} onChange={(e) => setDue(e.target.value)} /></Field>
        <MarkdownEditor label="Milestone description" value={desc} onChange={setDesc} owner={owner} repo={repo} rows={5} placeholder="What is this Milestone about?" />
      </div>
    </Dialog>
  );
}
