import { useEffect, useState } from "react";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Button } from "../components/Button";
import { VerifiedBadge } from "../components/VerifiedBadge";
import { LaneGraph } from "../components/LaneGraph";
import { ApiError, api } from "../lib/api";
import { ago, repoApi, repoBase, short, type CommitDoc, type CommitsDoc } from "../lib/browse";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { RepoCommitsMock } from "./RepoCommitsMock";
import { RepoGate } from "./RepoGate";

/**
 * History of a ref (SPEC §8.1): lane graph for the first 400 commits, subject, author and age, trailers
 * and the short SHA; more commits load a page at a time. `path` limits history to commits touching it.
 */
export function RepoCommits({ owner, repo, rest = "", path = "" }: { owner: string; repo: string; rest?: string; path?: string }) {
  return (
    <RepoGate owner={owner} repo={repo} mock={<RepoCommitsMock owner={owner} repo={repo} />}>
      {(d) => <CommitsBody owner={owner} repo={repo} rest={rest} path={path} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function CommitsBody({ owner, repo, rest, path, visibility }: { owner: string; repo: string; rest: string; path: string; visibility: string }) {
  const navigate = useNavigate();
  const base = repoBase(owner, repo);
  const [items, setItems] = useState<CommitDoc[]>([]);
  const [next, setNext] = useState<string | undefined>();
  const [err, setErr] = useState<ApiError>();
  const [loading, setLoading] = useState(true);
  const [ref, setRef] = useState(rest);
  const q = (cursor?: string) => `${repoApi(owner, repo)}/commits?ref=${encodeURIComponent(rest)}${path ? `&path=${encodeURIComponent(path)}` : ""}${cursor ? `&cursor=${cursor}` : ""}`;
  const load = (cursor?: string) => {
    setLoading(true);
    api<CommitsDoc>("GET", q(cursor))
      .then((d) => { setItems((p) => (cursor ? [...p, ...d.items] : d.items)); setNext(d.next_cursor); setRef(d.ref); setErr(undefined); })
      .catch((e) => setErr(e instanceof ApiError ? e : new ApiError(0, "error", String(e))))
      .finally(() => setLoading(false));
  };
  useEffect(() => { setItems([]); load(); }, [owner, repo, rest, path]); // eslint-disable-line react-hooks/exhaustive-deps
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" visibility={visibility} />
      <h2 className="h1" style={{ fontSize: 16, marginBottom: 12 }}>History of {ref || "the default branch"}{path && <> for <code>{path}</code></>}</h2>
      {err && <BrowseError error={err} home={base} />}
      {!err && (
        <Box>
          <table className="t commitg"><tbody>
            {items.map((c) => {
              const gen = c.trailers?.find((t) => t.key.toLowerCase() === "generated-by");
              return (
                <tr key={c.sha} data-row="" style={{ cursor: "pointer" }} onClick={() => navigate(`${base}/commit/${c.sha}`)}>
                  <td><LaneGraph graph={c.graph} agent={!!gen} /></td>
                  <td>
                    <div style={{ fontWeight: 550 }}>{c.subject}</div>
                    <div className="hint">{c.author.name} committed {ago(c.author.when)}{gen && <> · Generated-by {gen.value}</>}</div>
                  </td>
                  <td style={{ textAlign: "right" }}><VerifiedBadge state={c.verification} /></td>
                  <td style={{ width: 90 }}><code>{short(c.sha)}</code></td>
                </tr>
              );
            })}
          </tbody></table>
          {loading && <p className="hint" style={{ padding: 12 }} role="status">Loading…</p>}
          {!loading && items.length === 0 && <p className="hint" style={{ padding: 12 }}>No commits.</p>}
          {next && !loading && <div style={{ padding: 10 }}><Button onClick={() => load(next)}>Load more</Button></div>}
        </Box>
      )}
    </div>
  );
}
