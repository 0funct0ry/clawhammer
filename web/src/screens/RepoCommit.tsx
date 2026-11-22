import { useState } from "react";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Chip } from "../components/Chip";
import { DiffFiles } from "../components/DiffFiles";
import { api } from "../lib/api";
import { ago, repoApi, repoBase, short, type CommitDetailDoc } from "../lib/browse";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { RepoCommitMock } from "./RepoCommitMock";
import { RepoGate } from "./RepoGate";

/** One commit (SPEC §8.1): subject, body, author, parents, parsed trailers (Co-authored-by, Generated-by) and the diff against the first parent with split and whitespace options. */
export function RepoCommit({ owner, repo, sha }: { owner: string; repo: string; sha: string }) {
  return (
    <RepoGate owner={owner} repo={repo} mock={<RepoCommitMock owner={owner} repo={repo} sha={sha} />}>
      {(d) => <CommitBody owner={owner} repo={repo} sha={sha} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function CommitBody({ owner, repo, sha, visibility }: { owner: string; repo: string; sha: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const [ws, setWs] = useState(false);
  const url = `${repoApi(owner, repo)}/commits/${sha}`;
  const s = useApiGet<CommitDetailDoc>(`${url}${ws ? "?ignore_ws=1" : ""}`);
  const c = s.data;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" visibility={visibility} />
      {s.loading && !c && <p className="sub" role="status">Loading…</p>}
      {s.error && <BrowseError error={s.error} home={base} />}
      {c && (
        <>
          <h1 className="h1">{c.subject} <span className="num">{short(c.sha)}</span></h1>
          <div className="row" style={{ margin: "8px 0 14px", flexWrap: "wrap" }}>
            <b>{c.author.name}</b><span className="hint">committed {ago(c.author.when)}</span>
            {c.signed && <Chip>Signed</Chip>}
            <span className="hint">parent{c.parents.length === 1 ? "" : "s"}: {c.parents.length ? c.parents.map((p) => <Link key={p} to={`${base}/commit/${p}`}><code>{short(p)} </code></Link>) : "none (root commit)"}</span>
          </div>
          {c.body && <pre className="md" style={{ whiteSpace: "pre-wrap", padding: "0 0 12px", fontFamily: "inherit" }}>{c.body}</pre>}
          {!!c.trailers?.length && <Box style={{ padding: "10px 12px", marginBottom: 14 }}><code className="hint">{c.trailers.map((t) => <div key={t.key + t.value}>{t.key}: {t.value}</div>)}</code></Box>}
          <DiffFiles files={c.files} ignoreWs={ws} onIgnoreWs={setWs}
            loadFile={async (p) => (await api<CommitDetailDoc>("GET", `${url}?path=${encodeURIComponent(p)}${ws ? "&ignore_ws=1" : ""}`)).files.find((f) => f.path === p)} />
        </>
      )}
    </div>
  );
}
