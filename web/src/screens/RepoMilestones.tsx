import { useState } from "react";
import { MilestoneDialog } from "../components/MilestoneDialog";
import { PageContainer } from "../components/layout/PageContainer";
import { Button } from "../components/ui/Button";
import { ButtonGroup } from "../components/ui/ButtonGroup";
import { Card } from "../components/ui/Card";
import { Dialog } from "../components/ui/Dialog";
import { EmptyState } from "../components/ui/EmptyState";
import { Input } from "../components/ui/Input";
import { Progress } from "../components/ui/Progress";
import { Select } from "../components/ui/Select";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { issuesApi, type Milestone } from "../lib/issues";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { RepoGate } from "./RepoGate";

const SORTS = [{ value: "closest", label: "Closest due date" }, { value: "furthest", label: "Furthest due date" }, { value: "most", label: "Most complete" }, { value: "least", label: "Least complete" }, { value: "name", label: "Title" }];
const pct = (m: Milestone) => { const t = m.open_issues + m.closed_issues; return t ? Math.round((m.closed_issues / t) * 100) : 0; };
const due = (m: Milestone) => (m.due_on ? Date.parse(m.due_on) : Infinity);

/** Milestones page of a Repository (/:owner/:repo/milestones): Open/Closed with counts, search, sort, progress bars, due dates, and New Milestone / Edit / Close or Reopen / Delete (typed-title confirm) for signed-in users. */
export function RepoMilestones({ owner, repo }: { owner: string; repo: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <Body owner={owner} repo={repo} visibility={d.repo.visibility} />}</RepoGate>;
}

function Body({ owner, repo, visibility }: { owner: string; repo: string; visibility: string }) {
  const user = useUser();
  const [tick, setTick] = useState(0);
  const [state, setState] = useState<"open" | "closed">("open");
  const [text, setText] = useState("");
  const [sort, setSort] = useState("closest");
  const [edit, setEdit] = useState<Milestone | "new" | null>(null);
  const [del, setDel] = useState<Milestone | null>(null);
  const base = issuesApi(owner, repo);
  const s = useApiGet<{ milestones: Milestone[] }>(`${base}/milestones?n=${tick}`);
  const all = s.data?.milestones ?? [];
  const rows = all.filter((m) => m.state === state && m.title.toLowerCase().includes(text.toLowerCase())).sort((a, b) =>
    sort === "furthest" ? due(b) - due(a) : sort === "most" ? pct(b) - pct(a) : sort === "least" ? pct(a) - pct(b) : sort === "name" ? a.title.localeCompare(b.title) : due(a) - due(b));
  const reload = () => setTick((t) => t + 1);
  const act = async (fn: () => Promise<unknown>, ok: string) => { try { await fn(); toast(ok); reload(); } catch (e) { toast(errorText(e), "error"); } };
  const url = (m: Milestone) => `${base}/milestones/${encodeURIComponent(m.title)}`;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="issues" visibility={visibility} />
      <PageContainer className="!px-0 !pt-3">
        <div className="mb-3 flex flex-wrap items-center gap-2">
          <ButtonGroup>
            <Link to={`/${owner}/${repo}/labels`} className="inline-flex h-7 items-center rounded-md border border-input bg-card px-2.5 text-xs font-semibold hover:bg-accent hover:no-underline">Labels</Link>
            <Button size="sm" variant="secondary" aria-pressed>Milestones</Button>
          </ButtonGroup>
          <ButtonGroup>
            <Button size="sm" variant={state === "open" ? "secondary" : "outline"} aria-pressed={state === "open"} onClick={() => setState("open")}>{all.filter((m) => m.state === "open").length} Open</Button>
            <Button size="sm" variant={state === "closed" ? "secondary" : "outline"} aria-pressed={state === "closed"} onClick={() => setState("closed")}>{all.filter((m) => m.state === "closed").length} Closed</Button>
          </ButtonGroup>
          <Input className="min-w-40 flex-1" aria-label="Search Milestones" placeholder="Search…" value={text} onChange={(e) => setText(e.target.value)} />
          <Select label="Sort Milestones" options={SORTS} value={sort} onChange={setSort} className="w-48" />
          {user && <Button size="sm" onClick={() => setEdit("new")}>New Milestone</Button>}
        </div>
        <Card>
          {s.loading && !s.data && <p role="status" className="m-0 p-3 text-muted-foreground">Loading…</p>}
          {s.error && <p role="alert" className="m-0 p-3 text-destructive">{s.error.message}</p>}
          {s.data && rows.length === 0 && <EmptyState icon="milestone" title={`No ${state} Milestones`} description={user ? "Create a Milestone to group Issues toward a goal." : undefined} />}
          <ul className="m-0 list-none p-0">
            {rows.map((m) => (
              <li key={m.id} className="grid gap-1 border-b border-border-subtle px-4 py-3 last:border-0">
                <div className="flex flex-wrap items-center gap-2">
                  <Link to={`/${owner}/${repo}/issues?q=${encodeURIComponent(`is:open milestone:"${m.title}"`)}`}><b>{m.title}</b></Link>
                  {m.due_on && <span className="text-xs text-muted-foreground">Due {new Date(m.due_on).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" })}</span>}
                  <span className="flex-1" />
                  {user && <>
                    <Button size="xs" variant="outline" aria-label={`Edit ${m.title}`} onClick={() => setEdit(m)}>Edit</Button>
                    <Button size="xs" variant="outline" aria-label={`${state === "open" ? "Close" : "Reopen"} ${m.title}`} onClick={() => act(() => api("PATCH", url(m), { state: state === "open" ? "closed" : "open", description: m.description, due_on: m.due_on }), state === "open" ? "Closed" : "Reopened")}>{state === "open" ? "Close" : "Reopen"}</Button>
                    <Button size="xs" variant="destructive-outline" aria-label={`Delete ${m.title}`} onClick={() => setDel(m)}>Delete</Button>
                  </>}
                </div>
                {m.description && <div className="text-muted-foreground">{m.description}</div>}
                <Progress value={pct(m)} label={`${m.title} progress`} />
                <div className="text-xs text-muted-foreground">{pct(m)}% complete · {m.open_issues} open · {m.closed_issues} closed</div>
              </li>
            ))}
          </ul>
        </Card>
      </PageContainer>
      <MilestoneDialog open={edit !== null} owner={owner} repo={repo} milestone={edit && edit !== "new" ? edit : undefined} onClose={() => setEdit(null)} onSaved={() => { setEdit(null); reload(); }} />
      <Dialog open={del !== null} title="Delete Milestone" description="Issues keep existing; they just lose this Milestone." confirmName={del?.title} confirmLabel="Delete Milestone" onClose={() => setDel(null)}
        onConfirm={() => { const m = del; setDel(null); if (m) void act(() => api("DELETE", url(m)), `Deleted ${m.title}`); }} />
    </div>
  );
}
