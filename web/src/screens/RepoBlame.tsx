import { BlameTable } from "../components/BlameTable";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Button } from "../components/Button";
import { Kbd } from "../components/Kbd";
import { PathCrumbs } from "../components/PathCrumbs";
import { Icon } from "../icons/Icon";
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
          <div className="row" style={{ marginBottom: 10 }}>
            <Button onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "w" }))}><Icon name="branch" size={14} />{doc.ref}<Kbd>w</Kbd></Button>
            <PathCrumbs base={base} repo={repo} refName={doc.ref} path={doc.path} />
            <span style={{ flex: 1 }} />
            <a className="btn sm" href={`${base}/blob/${doc.ref}/${encodePath(doc.path)}`}>File</a>
          </div>
          <Box plain title={<span className="hint">Blame</span>}><BlameTable groups={doc.groups} base={base} /></Box>
        </>
      )}
    </div>
  );
}
