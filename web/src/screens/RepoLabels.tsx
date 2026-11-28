import { useState } from "react";
import { LabelDialog } from "../components/LabelDialog";
import { Label } from "../components/Label";
import { PageContainer } from "../components/layout/PageContainer";
import { Button } from "../components/ui/Button";
import { ButtonGroup } from "../components/ui/ButtonGroup";
import { Card } from "../components/ui/Card";
import { Dialog } from "../components/ui/Dialog";
import { EmptyState } from "../components/ui/EmptyState";
import { Input } from "../components/ui/Input";
import { Select } from "../components/ui/Select";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { issuesApi, type IssueLabel } from "../lib/issues";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { RepoGate } from "./RepoGate";

const SORTS = [{ value: "name", label: "Alphabetically" }, { value: "open", label: "Most open Issues" }, { value: "name-desc", label: "Reverse alphabetically" }];

/** Labels page of a Repository (/:owner/:repo/labels): Labels | Milestones switch, search, sort, New label, and rows with the label, description, open count (links to the filtered Issue list), Edit and Delete (typed-name confirm). Editing needs a signed-in user; the server enforces write access. */
export function RepoLabels({ owner, repo }: { owner: string; repo: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <Body owner={owner} repo={repo} visibility={d.repo.visibility} />}</RepoGate>;
}

function Body({ owner, repo, visibility }: { owner: string; repo: string; visibility: string }) {
  const user = useUser();
  const [tick, setTick] = useState(0);
  const [text, setText] = useState("");
  const [sort, setSort] = useState("name");
  const [edit, setEdit] = useState<IssueLabel | "new" | null>(null);
  const [del, setDel] = useState<IssueLabel | null>(null);
  const base = issuesApi(owner, repo);
  const s = useApiGet<{ labels: IssueLabel[] }>(`${base}/labels?n=${tick}`);
  const rows = (s.data?.labels ?? []).filter((l) => l.name.toLowerCase().includes(text.toLowerCase())).sort((a, b) =>
    sort === "open" ? (b.open_issues ?? 0) - (a.open_issues ?? 0) : sort === "name-desc" ? b.name.localeCompare(a.name) : a.name.localeCompare(b.name));
  const done = () => { setEdit(null); setTick((t) => t + 1); };
  const remove = async () => {
    if (!del) return;
    try { await api("DELETE", `${base}/labels/${encodeURIComponent(del.name)}`); toast(`Deleted label ${del.name}`); setDel(null); setTick((t) => t + 1); }
    catch (e) { toast(errorText(e), "error"); setDel(null); }
  };
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="issues" visibility={visibility} />
      <PageContainer className="!px-0 !pt-3">
        <div className="mb-3 flex flex-wrap items-center gap-2">
          <ButtonGroup>
            <Button size="sm" variant="secondary" aria-pressed>Labels</Button>
            <Link to={`/${owner}/${repo}/milestones`} className="inline-flex h-7 text-foreground items-center rounded-md border border-input bg-card px-2.5 text-xs font-semibold hover:bg-accent hover:no-underline">Milestones</Link>
          </ButtonGroup>
          <Input className="min-w-40 flex-1" aria-label="Search labels" placeholder="Search labels…" value={text} onChange={(e) => setText(e.target.value)} />
          <Select label="Sort labels" options={SORTS} value={sort} onChange={setSort} className="w-48" />
          {user && <Button size="sm" onClick={() => setEdit("new")}>New label</Button>}
        </div>
        <Card className="overflow-hidden">
          <div className="border-b border-border bg-secondary px-4 py-2 text-xs font-semibold">{rows.length} {rows.length === 1 ? "label" : "labels"}</div>
          {s.loading && !s.data && <p role="status" className="m-0 p-3 text-muted-foreground">Loading…</p>}
          {s.error && <p role="alert" className="m-0 p-3 text-destructive">{s.error.message}</p>}
          {s.data && rows.length === 0 && <EmptyState icon="tag" title="No labels" description={text ? `Nothing matches “${text}”.` : "Create a label to organise Issues."} />}
          <ul className="m-0 list-none p-0">
            {rows.map((l) => (
              <li key={l.id} className="flex flex-wrap items-center gap-3 border-b border-border-subtle px-4 py-2.5 last:border-0">
                <span className="w-44 flex-none"><Label name={l.name} color={l.color} /></span>
                <span className="min-w-0 flex-1 text-muted-foreground">{l.description}</span>
                <Link to={`/${owner}/${repo}/issues?q=${encodeURIComponent(`is:open label:"${l.name}"`)}`} className="text-xs">{l.open_issues ?? 0} open</Link>
                {user && <>
                  <Button size="xs" variant="outline" aria-label={`Edit label ${l.name}`} onClick={() => setEdit(l)}>Edit</Button>
                  <Button size="xs" variant="destructive-outline" aria-label={`Delete label ${l.name}`} onClick={() => setDel(l)}>Delete</Button>
                </>}
              </li>
            ))}
          </ul>
        </Card>
      </PageContainer>
      <LabelDialog open={edit !== null} owner={owner} repo={repo} label={edit && edit !== "new" ? edit : undefined} onClose={() => setEdit(null)} onSaved={done} />
      <Dialog open={del !== null} title="Delete label" description="The label is removed from every Issue and Pull Request that carries it." confirmName={del?.name} confirmLabel="Delete label" onClose={() => setDel(null)} onConfirm={remove} />
    </div>
  );
}
