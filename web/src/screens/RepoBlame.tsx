import { BlameTable } from "../components/BlameTable";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { FileToolbar } from "../components/repo/FileToolbar";
import { encodePath, repoApi, repoBase, type BlameDoc } from "../lib/browse";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { RepoGate } from "./RepoGate";

/** Blame view (SPEC §8.1): each run of lines is attributed to the commit that introduced it, with an age heat strip; the File button returns to the plain view. */
export function RepoBlame({ owner, repo, rest }: { owner: string; repo: string; rest: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <BlameBody owner={owner} repo={repo} rest={rest} visibility={d.repo.visibility} />}</RepoGate>;
}

function BlameBody({ owner, repo, rest, visibility }: { owner: string; repo: string; rest: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const s = useApiGet<BlameDoc>(`${repoApi(owner, repo)}/blame/${encodePath(rest)}`);
  const doc = s.data;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" visibility={visibility} />
      {s.loading && <p className="sub" role="status">Loading…</p>}
      {s.error && <BrowseError error={s.error} home={base} />}
      {doc && (
        <>
          <FileToolbar base={base} repo={repo} refName={doc.ref} sha={doc.sha} path={doc.path} mode="blame" raw={`/${owner}/${repo}/raw/${doc.ref}/${encodePath(doc.path)}`} />
          <Box plain title={<span className="hint">Blame</span>}><BlameTable groups={doc.groups} base={base} /></Box>
        </>
      )}
    </div>
  );
}
