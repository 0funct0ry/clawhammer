import { useEffect, useState } from "react";
import { IssueSidebar, type SidebarValue } from "../components/IssueSidebar";
import { MarkdownEditor } from "../components/MarkdownEditor";
import { Avatar } from "../components/Avatar";
import { PageContainer } from "../components/layout/PageContainer";
import { Button } from "../components/ui/Button";
import { Field } from "../components/ui/Field";
import { Input } from "../components/ui/Input";
import { Segmented } from "../components/ui/Segmented";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { issuesApi, type Issue, type IssueTemplate } from "../lib/issues";
import { useUser } from "../lib/session";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { RepoGate } from "./RepoGate";

const BLANK = "__blank";

/**
 * New Issue page (/:owner/:repo/issues/new): a template chooser (Blank issue plus templates from .clawhammer/ISSUE_TEMPLATE/, which fill the body,
 * labels and assignees), a required title, a tall MarkdownEditor with the suggest button off, and the sidebar pickers (Assignees, Labels, Milestone)
 * usable before the Issue exists. `?title=` and `?body=` pre-fill the form ("Reference in new issue"). Creates through POST /issues and opens the Issue.
 * Labels, assignees and a Milestone need write access; the server's refusal is shown inline.
 */
export function NewIssue({ owner, repo }: { owner: string; repo: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <Form owner={owner} repo={repo} visibility={d.repo.visibility} />}</RepoGate>;
}

function Form({ owner, repo, visibility }: { owner: string; repo: string; visibility: string }) {
  const user = useUser();
  const nav = useNavigate();
  const params = new URLSearchParams(window.location.search);
  const [title, setTitle] = useState(params.get("title") ?? "");
  const [body, setBody] = useState(params.get("body") ?? "");
  const [side, setSide] = useState<SidebarValue>({ labels: [], assignees: [], milestone: "" });
  const [templates, setTemplates] = useState<IssueTemplate[]>([]);
  const [tpl, setTpl] = useState(BLANK);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    api<{ templates: IssueTemplate[] }>("GET", `${issuesApi(owner, repo)}/issue-templates`).then((r) => setTemplates(r.templates)).catch(() => setTemplates([]));
  }, [owner, repo]);
  const choose = (file: string) => {
    setTpl(file);
    const t = templates.find((x) => x.file === file);
    setBody(t?.body ?? "");
    setSide((s) => ({ ...s, labels: t?.labels ?? [], assignees: t?.assignees ?? [] }));
  };
  if (!user) return <div className="page"><p className="sub" role="alert">Sign in to open an Issue.</p></div>;
  const submit = async () => {
    if (!title.trim()) { setErr("A title is required."); return; }
    setBusy(true); setErr("");
    try {
      const i = await api<Issue>("POST", `${issuesApi(owner, repo)}/issues`, { title, body, labels: side.labels, assignees: side.assignees, milestone: side.milestone });
      nav(`/${owner}/${repo}/issues/${i.number}`);
    } catch (e) { setErr(errorText(e)); setBusy(false); }
  };
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="issues" visibility={visibility} />
      <PageContainer className="!px-0 !pt-3">
        <h1 className="mb-3 mt-0 text-xl font-bold tracking-tight">New Issue</h1>
        {templates.length > 0 && <div className="mb-4"><Segmented label="Issue template" value={tpl} onChange={choose} options={[{ value: BLANK, label: "Blank issue" }, ...templates.map((t) => ({ value: t.file, label: t.name }))]} /></div>}
        <div className="grid2">
          <div className="flex gap-3">
            <Avatar who={user.username} />
            <form className="grid min-w-0 flex-1 gap-3" onSubmit={(e) => { e.preventDefault(); void submit(); }}>
              <Field label="Title" error={err}><Input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Title" required autoFocus /></Field>
              <MarkdownEditor label="Issue body" value={body} onChange={setBody} owner={owner} repo={repo} rows={14} minHeight={280} placeholder="Describe the problem. Markdown supported. ⌘Enter to create." onSubmit={submit} />
              <div className="flex justify-end gap-2">
                <Button variant="outline" onClick={() => nav(`/${owner}/${repo}/issues`)}>Cancel</Button>
                <Button type="submit" loading={busy}>Create Issue</Button>
              </div>
            </form>
          </div>
          <IssueSidebar creating value={side} onChange={(p) => setSide((s) => ({ ...s, ...p }))} owner={owner} repo={repo} signedIn />
        </div>
      </PageContainer>
    </div>
  );
}
