import { useEffect, useMemo, useState } from "react";
import { BulkActionBar, type BulkChange } from "../components/BulkActionBar";
import { FilterBar } from "../components/FilterBar";
import { IssueRow } from "../components/IssueRow";
import { PullRow } from "../components/PullRow";
import { PageContainer } from "../components/layout/PageContainer";
import { Button } from "../components/ui/Button";
import { ButtonGroup } from "../components/ui/ButtonGroup";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";
import { Input } from "../components/ui/Input";
import { Kbd } from "../components/ui/Kbd";
import { Pagination } from "../components/ui/Pagination";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { issuesApi, withState, type BulkResult, type IssueLabel, type IssuePage, type Milestone, type Person } from "../lib/issues";
import { useUser } from "../lib/session";
import { useLiveRev } from "../lib/useLiveRev";
import { useApiGet } from "../lib/useApiGet";
import { Link } from "../router/Link";
import { useNavigate } from "../router/hooks";
import { RepoHead } from "./RepoHead";

const PER_PAGE = 30;

/**
 * Body of a Repository's Issue or Pull Request list (mockup Issues / Pull Requests): header band, a toolbar with the Open/Closed
 * group (counts), query box (keeps `is:` `label:` `author:` syntax), Labels, Milestones and New; then a card holding the FilterBar
 * (select-all, dropdown filters; BulkActionBar while rows are selected), the rows and numbered Pagination.
 * Bulk changes go through `PATCH /repos/{o}/{r}/issues`; items the user may not change are reported, the rest still apply.
 * Keys: j/k move, o opens, x selects, c creates.
 */
export function CollabList({ kind, owner, repo, visibility }: { kind: "issues" | "pulls"; owner: string; repo: string; visibility: string }) {
  const user = useUser();
  const nav = useNavigate();
  const pulls = kind === "pulls";
  const base = issuesApi(owner, repo);
  const seed = () => new URLSearchParams(window.location.search).get("q") || "is:open";
  const [q, setQ] = useState(seed);
  const [text, setText] = useState(seed);
  const [page, setPage] = useState(1);
  const [tick, setTick] = useState(0);
  const [sel, setSel] = useState<Set<number>>(new Set());
  const [labels, setLabels] = useState<IssueLabel[]>([]);
  const [milestones, setMilestones] = useState<Milestone[]>([]);
  const [people, setPeople] = useState<Person[]>([]);
  const cursor = page > 1 ? String((page - 1) * PER_PAGE) : "";
  const liveRev = useLiveRev({ types: kind === "pulls" ? ["pull.*", "issue.*"] : ["issue.*"], repo: `${owner}/${repo}` });
  const s = useApiGet<IssuePage>(`${base}/${kind === "pulls" ? "pulls" : "issues"}?q=${encodeURIComponent(q)}&cursor=${cursor}&n=${tick}.${liveRev}`);

  useEffect(() => { const t = setTimeout(() => { setQ(text); setPage(1); }, 250); return () => clearTimeout(t); }, [text]);
  useEffect(() => { setSel(new Set()); }, [q, page]);
  useEffect(() => {
    api<{ labels: IssueLabel[] }>("GET", `${base}/labels`).then((r) => setLabels(r.labels)).catch(() => {});
    api<{ milestones: Milestone[] }>("GET", `${base}/milestones`).then((r) => setMilestones(r.milestones)).catch(() => {});
    if (user) api<{ principals: Person[] }>("GET", "/mentionables?prefix=").then((r) => setPeople(r.principals)).catch(() => {});
  }, [base, user]);
  const create = () => nav(pulls ? `/${owner}/${repo}/compare` : `/${owner}/${repo}/issues/new`);
  useEffect(() => {
    const ev = pulls ? "cwh:new-pull" : "cwh:new-issue";
    const open = () => user && create();
    window.addEventListener(ev, open);
    return () => window.removeEventListener(ev, open);
  });

  const rows = s.data?.issues ?? [];
  const isOpen = !/\bis:closed\b/.test(q);
  const total = isOpen ? s.data?.open_count ?? 0 : s.data?.closed_count ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / PER_PAGE));
  const apply = (v: string) => { setText(v); setQ(v); setPage(1); };
  const toggle = (n: number, on: boolean) => setSel((p) => { const c = new Set(p); if (on) c.add(n); else c.delete(n); return c; });

  const bulk = async (c: BulkChange) => {
    const body = { numbers: [...sel], ...c, assignees: c.assignees?.map((a) => (a === "@me" ? user?.username ?? a : a)) };
    try {
      const r = await api<{ results: BulkResult[] }>("PATCH", `${base}/issues`, body);
      const failed = r.results.filter((x) => !x.ok);
      if (failed.length) toast(`${r.results.length - failed.length} updated, ${failed.length} failed: ${failed[0].message ?? failed[0].rule}`, "error");
      else toast(`Updated ${r.results.length} ${r.results.length === 1 ? "item" : "items"}`);
      setSel(new Set());
      setTick((t) => t + 1);
    } catch (e) { toast(errorText(e), "error"); }
  };

  const Row = pulls ? PullRow : IssueRow;
  const noun = pulls ? "Pull Requests" : "Issues";
  const empty = useMemo(() => q.trim() === "is:open"
    ? <EmptyState icon={pulls ? "pr" : "issue"} title={`No open ${noun} yet`} description={user ? `Press c to ${pulls ? "open one" : "create the first one"}.` : undefined} />
    : <EmptyState icon={pulls ? "pr" : "issue"} title={`No ${noun} match`} description={<>Nothing matches <code>{q.trim()}</code>. Clear the filter or try <code>is:open</code>.</>} />, [q, pulls, noun, user]);

  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab={kind} visibility={visibility} />
      <PageContainer className="!px-0 !pt-3">
        <div className="mb-3 flex flex-wrap items-center gap-2">
          <ButtonGroup>
            <Button size="sm" variant={isOpen ? "secondary" : "outline"} aria-pressed={isOpen} onClick={() => apply(withState(q, "open"))}>{s.data?.open_count ?? 0} Open</Button>
            <Button size="sm" variant={isOpen ? "outline" : "secondary"} aria-pressed={!isOpen} onClick={() => apply(withState(q, "closed"))}>{s.data?.closed_count ?? 0} Closed</Button>
          </ButtonGroup>
          <Input className="min-w-40 flex-1" aria-label={`Filter ${noun}`} value={text} onChange={(e) => setText(e.target.value)} />
          <Link to={`/${owner}/${repo}/labels`} className="inline-flex h-7 items-center rounded-md border border-input bg-card px-2.5 text-xs font-semibold hover:bg-accent hover:no-underline">Labels</Link>
          <Link to={`/${owner}/${repo}/milestones`} className="inline-flex h-7 items-center rounded-md border border-input bg-card px-2.5 text-xs font-semibold hover:bg-accent hover:no-underline">Milestones</Link>
          {user && <Button size="sm" onClick={create}>New {pulls ? "Pull Request" : "Issue"}<Kbd>c</Kbd></Button>}
        </div>
        <Card className="overflow-hidden">
          <FilterBar kind={kind} q={q} onQuery={apply} labels={labels} milestones={milestones} people={people} total={rows.length} selected={sel.size}
            onSelectAll={(all) => setSel(all ? new Set(rows.map((r) => r.number)) : new Set())}
            bulk={<BulkActionBar count={sel.size} labels={labels} milestones={milestones} people={people} canAssign={!pulls} onApply={bulk} onClear={() => setSel(new Set())} />} />
          {s.loading && !s.data && <p role="status" className="m-0 p-3 text-muted-foreground">Loading…</p>}
          {s.error && <p role="alert" className="m-0 p-3 text-destructive">{s.error.message}</p>}
          {s.data && <div className="list" id="ilist">{rows.map((i) => <Row key={i.id} issue={i} selected={sel.has(i.number)} onSelect={user ? (v) => toggle(i.number, v) : undefined} />)}</div>}
          {s.data && rows.length === 0 && empty}
          {pageCount > 1 && <Pagination page={page} pageCount={pageCount} onChange={setPage} />}
        </Card>
        <p className="mt-2 text-xs text-muted-foreground"><Kbd>j</Kbd> <Kbd>k</Kbd> move · <Kbd>o</Kbd> open · <Kbd>x</Kbd> select</p>
      </PageContainer>
    </div>
  );
}
