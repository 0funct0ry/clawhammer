import { useEffect, useMemo, useState } from "react";
import { BrowseError } from "../components/BrowseError";
import { CommitFilters } from "../components/repo/CommitFilters";
import { CommitRow } from "../components/repo/CommitRow";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { ApiError, api } from "../lib/api";
import { repoApi, repoBase, type CommitDoc, type CommitsDoc, type RefDoc } from "../lib/browse";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { RepoGate } from "./RepoGate";

/**
 * History of a ref: branch picker, search (message, author, SHA), Author filter, rows grouped by day, and Newer / Older
 * paging over the server's cursor. The lane graph shows only for unfiltered history. `path` limits history to commits
 * touching it.
 */
export function RepoCommits({ owner, repo, rest = "", path = "" }: { owner: string; repo: string; rest?: string; path?: string }) {
  return (
    <RepoGate owner={owner} repo={repo}>
      {(d) => <CommitsBody owner={owner} repo={repo} rest={rest || d.repo.default_branch} path={path} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

const day = (iso: string) => new Date(iso).toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" });

function CommitsBody({ owner, repo, rest, path, visibility }: { owner: string; repo: string; rest: string; path: string; visibility: string }) {
  const nav = useNavigate();
  const base = repoBase(owner, repo);
  const [refName, setRefName] = useState(rest);
  const [text, setText] = useState("");
  const [q, setQ] = useState("");
  const [authorText, setAuthorText] = useState("");
  const [author, setAuthor] = useState("");
  const [cursors, setCursors] = useState<string[]>([""]); // cursor of each visited page; last = current
  const [doc, setDoc] = useState<CommitsDoc>();
  const [err, setErr] = useState<ApiError>();
  const [loading, setLoading] = useState(true);
  const branches = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/branches`);
  const tags = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/tags`);
  const names = [...(branches.data?.items ?? []), ...(tags.data?.items ?? [])].map((r) => r.name);

  useEffect(() => { const t = setTimeout(() => { setQ(text); setAuthor(authorText); }, 250); return () => clearTimeout(t); }, [text, authorText]);
  useEffect(() => { setCursors([""]); }, [refName, q, author, path]);
  const cursor = cursors[cursors.length - 1];
  useEffect(() => {
    let live = true;
    setLoading(true);
    const qs = new URLSearchParams({ ref: refName, limit: "30" });
    if (path) qs.set("path", path);
    if (cursor) qs.set("cursor", cursor);
    if (q) qs.set("q", q);
    if (author) qs.set("author", author);
    api<CommitsDoc>("GET", `${repoApi(owner, repo)}/commits?${qs}`)
      .then((d) => { if (live) { setDoc(d); setErr(undefined); } })
      .catch((e) => { if (live) setErr(e instanceof ApiError ? e : new ApiError(0, "error", String(e))); })
      .finally(() => { if (live) setLoading(false); });
    return () => { live = false; };
  }, [owner, repo, refName, path, cursor, q, author]);

  const groups = useMemo(() => {
    const out: { label: string; items: CommitDoc[] }[] = [];
    for (const c of doc?.items ?? []) {
      const label = day(c.author.when);
      if (out.length === 0 || out[out.length - 1].label !== label) out.push({ label, items: [] });
      out[out.length - 1].items.push(c);
    }
    return out;
  }, [doc]);
  const filtered = !!(q || author);
  return (
    <>
      <RepoHead owner={owner} repo={repo} tab="code" visibility={visibility} />
      <div className="page">
        <h2 className="m-0 mb-3 text-base font-semibold">Commits{path && <> for <code>{path}</code></>}</h2>
        <CommitFilters refName={refName} names={names} onRef={(v) => { setRefName(v); nav(`${base}/commits/${v}`, { replace: true }); }} q={text} onQ={setText} author={authorText} onAuthor={setAuthorText} />
        {err && <BrowseError error={err} home={base} />}
        {!err && (
          <>
            {groups.map((g) => (
              <section key={g.label} aria-label={`Commits on ${g.label}`} className="mb-3">
                <h3 className="m-0 mb-1.5 text-xs font-semibold text-muted-foreground">Commits on {g.label}</h3>
                <Card><ul className="m-0 list-none p-0">{g.items.map((c) => <CommitRow key={c.sha} base={base} commit={c} />)}</ul></Card>
              </section>
            ))}
            {loading && <p className="sub" role="status">Loading…</p>}
            {!loading && groups.length === 0 && <Card className="p-6 text-muted-foreground">{filtered ? "No commits match your search." : "No commits."}</Card>}
            <div className="flex justify-center gap-2 pt-1">
              <Button variant="outline" size="sm" disabled={cursors.length === 1 || loading} onClick={() => setCursors((c) => c.slice(0, -1))}>Newer</Button>
              <Button variant="outline" size="sm" disabled={!doc?.next_cursor || loading} onClick={() => setCursors((c) => [...c, doc?.next_cursor ?? ""])}>Older</Button>
            </div>
          </>
        )}
      </div>
    </>
  );
}
