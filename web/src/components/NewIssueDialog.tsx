import { useEffect, useState } from "react";
import { Button } from "./Button";
import { Dialog } from "./Dialog";
import { FormError } from "./FormError";
import { Input } from "./Input";
import { Label } from "./Label";
import { LabelMenu } from "./LabelMenu";
import { MarkdownEditor } from "./MarkdownEditor";
import { Menu } from "./Menu";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { issuesApi, type Issue, type IssueLabel, type IssueTemplate } from "../lib/issues";

/**
 * "New Issue" dialog: title, Markdown body with preview and @/# completion, optional template (from
 * .clawhammer/issue_templates, which pre-fills the body and labels) and labels. Creates through
 * POST /issues and calls `onCreated` with the new Issue. Labels are offered to everyone; the server
 * refuses them for people without write access and the message is shown inline.
 */
export function NewIssueDialog({ open, owner, repo, onClose, onCreated }: { open: boolean; owner: string; repo: string; onClose: () => void; onCreated: (i: Issue) => void }) {
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [labels, setLabels] = useState<string[]>([]);
  const [all, setAll] = useState<IssueLabel[]>([]);
  const [templates, setTemplates] = useState<IssueTemplate[]>([]);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!open) return;
    setTitle(""); setBody(""); setLabels([]); setErr("");
    api<{ labels: IssueLabel[] }>("GET", `${issuesApi(owner, repo)}/labels`).then((r) => setAll(r.labels)).catch(() => setAll([]));
    api<{ templates: IssueTemplate[] }>("GET", `${issuesApi(owner, repo)}/issue-templates`).then((r) => setTemplates(r.templates)).catch(() => setTemplates([]));
  }, [open, owner, repo]);

  const submit = async () => {
    if (!title.trim()) { setErr("A title is required."); return; }
    setBusy(true); setErr("");
    try {
      const i = await api<Issue>("POST", `${issuesApi(owner, repo)}/issues`, { title, body, labels });
      onCreated(i);
    } catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };

  return (
    <Dialog open={open} title="New Issue" onClose={onClose} footer={<><Button onClick={onClose}>Cancel</Button><Button variant="pri" disabled={busy} onClick={submit}>Create Issue</Button></>}>
      <div style={{ display: "grid", gap: 10 }}>
        <Input aria-label="Issue title" placeholder="Title" value={title} onChange={(e) => setTitle(e.target.value)} autoFocus />
        <div className="row" style={{ flexWrap: "wrap" }}>
          {templates.length > 0 && <Menu label="Template" trigger="Template" items={templates.map((t) => ({ id: t.file, label: <>{t.name}<span className="hint"> {t.about}</span></>, onSelect: () => { setBody(t.body); setLabels(t.labels ?? []); } }))} />}
          <LabelMenu labels={all} selected={labels} onToggle={(n) => setLabels((s) => (s.includes(n) ? s.filter((x) => x !== n) : [...s, n]))} />
          {all.filter((l) => labels.includes(l.name)).map((l) => <Label key={l.id} name={l.name} color={l.color} />)}
        </div>
        <MarkdownEditor label="Issue body" value={body} onChange={setBody} owner={owner} repo={repo} placeholder="Describe the problem. Markdown supported. ⌘Enter to create." onSubmit={submit} />
        <FormError message={err} />
      </div>
    </Dialog>
  );
}
