import { useEffect, useState } from "react";
import { api } from "../../lib/api";
import { errorText } from "../../lib/errorText";
import { issuesApi, type Issue } from "../../lib/issues";
import { FormError } from "../FormError";
import { MarkdownEditor } from "../MarkdownEditor";
import { Button } from "../ui/Button";
import { Checkbox } from "../ui/Checkbox";
import { Input } from "../ui/Input";
import { PullPickers, type PullPicks } from "./PullPickers";

/**
 * The "New Pull Request" form of the Compare page: title (derived from the first commit when empty), a tall Markdown body
 * prefilled from `.clawhammer/pull_request_template.md`, a Draft option and the sidebar pickers (reviewers, assignees,
 * labels, milestone). Creates through POST /pulls with everything in one request (`headRepo`, an `owner/name` fork, makes it a cross-repository Pull Request); the server's refusals show inline
 * `warnings` list from the picker step is surfaced after creation by calling `onCreated` with the Pull Request.
 */
export function NewPullForm({ owner, repo, head, base, headRepo, onCreated }: { owner: string; repo: string; head: string; base: string; headRepo?: string; onCreated: (i: Issue) => void }) {
  const [title, setTitle] = useState("");
  const [body, setBody] = useState("");
  const [draft, setDraft] = useState(false);
  const [picks, setPicks] = useState<PullPicks>({ reviewers: [], assignees: [], labels: [], milestone: "" });
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => { api<{ body: string }>("GET", `${issuesApi(owner, repo)}/pulls/template`).then((r) => setBody(r.body)).catch(() => {}); }, [owner, repo]);
  const submit = async () => {
    setBusy(true); setErr("");
    try { onCreated(await api<Issue>("POST", `${issuesApi(owner, repo)}/pulls`, { title, body, head, base, draft, head_repo: headRepo, ...picks })); }
    catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };
  return (
    <form aria-label="New Pull Request" onSubmit={(e) => { e.preventDefault(); void submit(); }} className="grid gap-4 lg:grid-cols-[1fr_240px]">
      <div className="grid content-start gap-3">
        <Input aria-label="Pull Request title" placeholder="Title (from the first commit when empty)" value={title} onChange={(e) => setTitle(e.target.value)} />
        <MarkdownEditor label="Pull Request body" value={body} onChange={setBody} owner={owner} repo={repo} minHeight={240} rows={10}
          placeholder="What does this change and why? Write Fixes #N to close an Issue on merge. ⌘Enter to create." onSubmit={submit} />
        <div className="flex flex-wrap items-center gap-3">
          <Checkbox label="Create as draft" checked={draft} onChange={(e) => setDraft(e.target.checked)} />
          <span className="flex-1" />
          <Button type="submit" loading={busy}>{draft ? "Create draft Pull Request" : "Create Pull Request"}</Button>
        </div>
        <FormError message={err} />
      </div>
      <PullPickers owner={owner} repo={repo} value={picks} onChange={setPicks} />
    </form>
  );
}
