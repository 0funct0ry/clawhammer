import { useEffect, useState } from "react";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Button } from "../components/Button";
import { Input } from "../components/Input";
import { Kbd } from "../components/Kbd";
import { NewPullDialog } from "../components/NewPullDialog";
import { PullRow } from "../components/PullRow";
import { api } from "../lib/api";
import { issuesApi, toggleFilter, withState, type IssuePage } from "../lib/issues";
import { pullPath } from "../lib/pulls";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { PullListMock } from "./PullListMock";
import { RepoGate } from "./RepoGate";

/** Pull Request list of a Repository: search box (Issue syntax, "is:pr" implied), open/closed counts, Open Pull Request (`c`) and keyboard-navigable rows. The demo Organization keeps the mockup list. */
export function PullList({ owner, repo }: { owner: string; repo: string }) {
  return (
    <RepoGate owner={owner} repo={repo} mock={<PullListMock owner={owner} repo={repo} />}>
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
  const base = `${issuesApi(owner, repo)}/pulls`;
  const s = useApiGet<IssuePage>(`${base}?q=${encodeURIComponent(q)}`);

  useEffect(() => { const t = setTimeout(() => setQ(text), 250); return () => clearTimeout(t); }, [text]);
  useEffect(() => { setMore([]); setCursor(""); }, [q]);
  useEffect(() => {
    const open = () => user && setCreating(true);
    window.addEventListener("cwh:new-pull", open);
    return () => window.removeEventListener("cwh:new-pull", open);
  }, [user]);

  const next = cursor || s.data?.next_cursor || "";
  const loadMore = async () => {
    const r = await api<IssuePage>("GET", `${base}?q=${encodeURIComponent(q)}&cursor=${next}`);
    setMore((m) => [...m, ...r.issues]);
    setCursor(r.next_cursor);
  };
  const rows = [...(s.data?.issues ?? []), ...more];
  const isOpen = !/\bis:closed\b/.test(q);
  const apply = (v: string) => { setText(v); setQ(v); };

  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="pulls" visibility={visibility} />
      <div className="row" style={{ marginBottom: 10 }}>
        <Input style={{ maxWidth: 520 }} aria-label="Filter Pull Requests" value={text} onChange={(e) => setText(e.target.value)} />
        <Button onClick={() => apply(toggleFilter(q, "author", "@me"))}>Mine</Button>
        <span style={{ flex: 1 }} />
        {user && <Button variant="pri" onClick={() => setCreating(true)}>Open Pull Request<Kbd style={{ background: "transparent", color: "#fff", borderColor: "#ffffff66" }}>c</Kbd></Button>}
      </div>
      <Box plain title={<>
        <button type="button" className="linklike" aria-pressed={isOpen} style={{ fontWeight: isOpen ? 700 : 400 }} onClick={() => apply(withState(q, "open"))}>{s.data?.open_count ?? 0} open</button>
        <button type="button" className="linklike hint" aria-pressed={!isOpen} style={{ fontWeight: isOpen ? 400 : 700, marginLeft: 12 }} onClick={() => apply(withState(q, "closed"))}>{s.data?.closed_count ?? 0} closed</button>
      </>} right="j / k to move, o to open">
        {s.loading && <p className="sub" role="status" style={{ padding: 12 }}>Loading…</p>}
        {s.error && <BrowseError error={s.error} home={`/${owner}/${repo}`} />}
        {s.data && (
          <div className="list" id="ilist">
            {rows.map((i) => <PullRow key={i.id} issue={i} />)}
            {rows.length === 0 && <div className="empty">{q.trim() === "is:open" ? <>No open Pull Requests yet.{user && " Press c to open one."}</> : <>No Pull Requests match <code>{q.trim()}</code>.</>}</div>}
          </div>
        )}
        {next && <div style={{ padding: 10, textAlign: "center" }}><Button onClick={loadMore}>Load more</Button></div>}
      </Box>
      <NewPullDialog open={creating} owner={owner} repo={repo} onClose={() => setCreating(false)} onCreated={(i) => { setCreating(false); nav(pullPath(owner, repo, i.number)); }} />
    </div>
  );
}
