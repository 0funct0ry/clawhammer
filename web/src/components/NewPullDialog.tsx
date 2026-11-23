import { useEffect, useState } from "react";
import { Button } from "./Button";
import { Dialog } from "./Dialog";
import { FormError } from "./FormError";
import { Input } from "./Input";
import { MarkdownEditor } from "./MarkdownEditor";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { issuesApi, type Issue } from "../lib/issues";

/**
 * "Open Pull Request" dialog: head and base branches (prefilled from the compare page, typed on the
 * list), title, Markdown body prefilled from `.clawhammer/pull_request_template.md`, and a draft
 * checkbox. Creates through POST /pulls and calls `onCreated`; the server's refusals (same branch, no
 * changes, duplicate) show inline. An empty title is derived from the first commit by the server.
 */
export function NewPullDialog({ open, owner, repo, head = "", base = "", onClose, onCreated }: {
  open: boolean; owner: string; repo: string; head?: string; base?: string; onClose: () => void; onCreated: (i: Issue) => void;
}) {
  const [h, setH] = useState(head);
  const [b, setB] = useState(base);
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [draft, setDraft] = useState(false);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const api0 = issuesApi(owner, repo);

  useEffect(() => {
    if (!open) return;
    setH(head); setB(base); setTitle(""); setBody(""); setDraft(false); setErr("");
    api<{ body: string }>("GET", `${api0}/pulls/template`).then((r) => setBody(r.body)).catch(() => {});
  }, [open, head, base, api0]);

  const submit = async () => {
    if (!h.trim()) { setErr("Choose a head branch."); return; }
    setBusy(true); setErr("");
    try { onCreated(await api<Issue>("POST", `${api0}/pulls`, { title, body, head: h.trim(), base: b.trim(), draft })); }
    catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };

  return (
    <Dialog open={open} title="Open Pull Request" onClose={onClose} footer={<><Button onClick={onClose}>Cancel</Button><Button variant="pri" disabled={busy} onClick={submit}>{draft ? "Create draft" : "Create Pull Request"}</Button></>}>
      <div style={{ display: "grid", gap: 10 }}>
        <div className="row">
          <Input aria-label="Base branch" placeholder="base (default branch)" value={b} onChange={(e) => setB(e.target.value)} />
          <span className="hint">←</span>
          <Input aria-label="Head branch" placeholder="head branch" value={h} onChange={(e) => setH(e.target.value)} />
        </div>
        <Input aria-label="Pull Request title" placeholder="Title (from the first commit when empty)" value={title} onChange={(e) => setTitle(e.target.value)} autoFocus />
        <MarkdownEditor label="Pull Request body" value={body} onChange={setBody} owner={owner} repo={repo} placeholder="What does this change and why? Write Fixes #N to close an Issue on merge. ⌘Enter to create." onSubmit={submit} />
        <label className="hint"><input type="checkbox" checked={draft} onChange={(e) => setDraft(e.target.checked)} /> Open as a draft</label>
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
