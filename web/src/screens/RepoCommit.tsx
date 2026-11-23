import { useState } from "react";
import { BrowseError } from "../components/BrowseError";
import { DiffFiles } from "../components/DiffFiles";
import { CommitHeaderCard } from "../components/repo/CommitHeaderCard";
import { api } from "../lib/api";
import { repoApi, repoBase, type CommitDetailDoc } from "../lib/browse";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { RepoGate } from "./RepoGate";

/** One commit (SPEC §8.1): subject, body, author, parents, parsed trailers (Co-authored-by, Generated-by) and the diff against the first parent with split and whitespace options. */
export function RepoCommit({ owner, repo, sha }: { owner: string; repo: string; sha: string }) {
  return (
    <RepoGate owner={owner} repo={repo}>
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
          <CommitHeaderCard base={base} commit={c} />
          <p className="mb-2 mt-0 text-[13px] text-muted-foreground">Showing <b className="text-foreground">{c.files.length}</b> changed file{c.files.length === 1 ? "" : "s"}</p>
          <DiffFiles files={c.files} ignoreWs={ws} onIgnoreWs={setWs}
            loadFile={async (p) => (await api<CommitDetailDoc>("GET", `${url}?path=${encodeURIComponent(p)}${ws ? "&ignore_ws=1" : ""}`)).files.find((f) => f.path === p)} />
        </>
      )}
    </div>
  );
}
