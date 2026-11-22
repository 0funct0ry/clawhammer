import { useEffect, useState } from "react";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Button } from "../components/Button";
import { AssigneeMenu } from "../components/AssigneeMenu";
import { Input } from "../components/Input";
import { IssueRow } from "../components/IssueRow";
import { Kbd } from "../components/Kbd";
import { LabelMenu } from "../components/LabelMenu";
import { NewIssueDialog } from "../components/NewIssueDialog";
import { api } from "../lib/api";
import { hasFilter, issuesApi, toggleFilter, withState, type IssueLabel, type IssuePage, type Person } from "../lib/issues";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { IssueListMock } from "./IssueListMock";
import { RepoGate } from "./RepoGate";

/** Issue list of a Repository: search box (SPEC §9.2 syntax), Labels/Assignee menus, open/closed counts, New Issue (`c`) and keyboard-navigable rows. The demo Organization keeps the mockup list. */
export function IssueList({ owner, repo }: { owner: string; repo: string }) {
  return (
    <RepoGate owner={owner} repo={repo} mock={<IssueListMock owner={owner} repo={repo} />}>
      {(d) => <ListBody owner={owner} repo={repo} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function ListBody({ owner, repo, visibility }: { owner: string; repo: string; visibility: string }) {
  const user = useUser();
  const nav = useNavigate();
  const [text, setText] = useState("is:open");
  const [q, setQ] = useState("is:open");
  const [more, setMore] = useState<IssuePage["issues"]>([]);
  const [cursor, setCursor] = useState("");
  const [creating, setCreating] = useState(false);
  const [labels, setLabels] = useState<IssueLabel[]>([]);
  const [people, setPeople] = useState<Person[]>([]);
  const base = issuesApi(owner, repo);
  const s = useApiGet<IssuePage>(`${base}/issues?q=${encodeURIComponent(q)}`);

  useEffect(() => { const t = setTimeout(() => setQ(text), 250); return () => clearTimeout(t); }, [text]);
  useEffect(() => { setMore([]); setCursor(""); }, [q]);
  useEffect(() => {
    api<{ labels: IssueLabel[] }>("GET", `${base}/labels`).then((r) => setLabels(r.labels)).catch(() => {});
    if (user) api<{ principals: Person[] }>("GET", "/mentionables?prefix=").then((r) => setPeople(r.principals)).catch(() => {});
  }, [base, user]);
  useEffect(() => {
    const open = () => user && setCreating(true);
    window.addEventListener("cwh:new-issue", open);
    return () => window.removeEventListener("cwh:new-issue", open);
  }, [user]);

  const next = cursor || s.data?.next_cursor || "";
  const loadMore = async () => {
    const r = await api<IssuePage>("GET", `${base}/issues?q=${encodeURIComponent(q)}&cursor=${next}`);
    setMore((m) => [...m, ...r.issues]);
    setCursor(r.next_cursor);
  };
  const rows = [...(s.data?.issues ?? []), ...more];
  const isOpen = !/\bis:closed\b/.test(q);
  const selLabels = labels.filter((l) => hasFilter(q, "label", l.name)).map((l) => l.name);
  const apply = (v: string) => { setText(v); setQ(v); };

  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="issues" visibility={visibility} />
      <div className="row" style={{ marginBottom: 10 }}>
        <Input style={{ maxWidth: 520 }} aria-label="Filter Issues" value={text} onChange={(e) => setText(e.target.value)} />
        <LabelMenu labels={labels} selected={selLabels} onToggle={(n) => apply(toggleFilter(q, "label", n))} />
        <AssigneeMenu people={[{ id: "me", slug: "@me", kind: "user" }, ...people]} selected={[]} onToggle={(slug) => apply(toggleFilter(q, "assignee", slug))} />
        <span style={{ flex: 1 }} />
        {user && <Button variant="pri" onClick={() => setCreating(true)}>New Issue<Kbd style={{ background: "transparent", color: "#fff", borderColor: "#ffffff66" }}>c</Kbd></Button>}
      </div>
      <Box plain title={<>
        <button type="button" className="linklike" aria-pressed={isOpen} style={{ fontWeight: isOpen ? 700 : 400 }} onClick={() => apply(withState(q, "open"))}>{s.data?.open_count ?? 0} open</button>
        <button type="button" className="linklike hint" aria-pressed={!isOpen} style={{ fontWeight: isOpen ? 400 : 700, marginLeft: 12 }} onClick={() => apply(withState(q, "closed"))}>{s.data?.closed_count ?? 0} closed</button>
      </>} right="j / k to move, o to open, x to select">
        {s.loading && <p className="sub" role="status" style={{ padding: 12 }}>Loading…</p>}
        {s.error && <BrowseError error={s.error} home={`/${owner}/${repo}`} />}
        {s.data && (
          <div className="list" id="ilist">
            {rows.map((i) => <IssueRow key={i.id} issue={i} />)}
            {rows.length === 0 && <div className="empty">{q.trim() === "is:open" ? <>No open Issues yet.{user && " Press c to create the first one."}</> : <>No Issues match <code>{q.trim()}</code>. Clear the filter or try <code>is:open</code>.</>}</div>}
          </div>
        )}
        {next && <div style={{ padding: 10, textAlign: "center" }}><Button onClick={loadMore}>Load more</Button></div>}
      </Box>
      <NewIssueDialog open={creating} owner={owner} repo={repo} onClose={() => setCreating(false)} onCreated={(i) => { setCreating(false); nav(`/${owner}/${repo}/issues/${i.number}`); }} />
    </div>
  );
}
