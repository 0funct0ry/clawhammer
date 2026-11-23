import { useState } from "react";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { NewPullDialog } from "../components/NewPullDialog";
import { pullPath } from "../lib/pulls";
import { useUser } from "../lib/session";
import { useNavigate } from "../router/hooks";
import { DiffFiles } from "../components/DiffFiles";
import { api } from "../lib/api";
import { ago, repoApi, repoBase, short, type CompareDoc } from "../lib/browse";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { RepoGate } from "./RepoGate";

/** Compare view for `<base>...<head>` (three-dot: from the merge base): ahead/behind, the commits in the range and the changed files. Signed-in users can Open Pull Request from the range. */
export function RepoCompare({ owner, repo, range }: { owner: string; repo: string; range: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <CompareBody owner={owner} repo={repo} range={range} visibility={d.repo.visibility} />}</RepoGate>;
}

function CompareBody({ owner, repo, range, visibility }: { owner: string; repo: string; range: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const user = useUser();
  const nav = useNavigate();
  const [ws, setWs] = useState(false);
  const [opening, setOpening] = useState(false);
  const [baseRef, headRef] = range.split("...");
  const url = `${repoApi(owner, repo)}/compare/${range.split("/").map(encodeURIComponent).join("/")}`;
  const s = useApiGet<CompareDoc>(`${url}${ws ? "?ignore_ws=1" : ""}`);
  const c = s.data;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" visibility={visibility} />
      <h2 className="h1" style={{ fontSize: 16, marginBottom: 12 }}>Comparing <code>{range.replace("...", " ... ")}</code></h2>
      {s.loading && !c && <p className="sub" role="status">Loading…</p>}
      {s.error && <BrowseError error={s.error} home={base} />}
      {c && (
        <>
          <div className="row" style={{ marginBottom: 12 }}>
            <Chip tone="ok">{c.ahead} ahead</Chip><Chip>{c.behind} behind</Chip>
            <span style={{ flex: 1 }} />
            {user && headRef && <Button variant="pri" disabled={c.ahead === 0} onClick={() => setOpening(true)}>Open Pull Request</Button>}
          </div>
          <Box title="Commits" right={c.commits.length} style={{ marginBottom: 14 }}>
            <table className="t"><tbody>
              {c.commits.map((x) => (
                <tr key={x.sha} data-row=""><td><Link to={`${base}/commit/${x.sha}`}>{x.subject}</Link><div className="hint">{x.author.name}, {ago(x.author.when)}</div></td><td style={{ width: 90 }}><code>{short(x.sha)}</code></td></tr>
              ))}
              {c.commits.length === 0 && <tr><td className="hint">Nothing to compare: the branches are identical.</td></tr>}
            </tbody></table>
          </Box>
          <DiffFiles files={c.files} ignoreWs={ws} onIgnoreWs={setWs}
            loadFile={async (p) => (await api<CompareDoc>("GET", `${url}?path=${encodeURIComponent(p)}${ws ? "&ignore_ws=1" : ""}`)).files.find((f) => f.path === p)} />
        </>
      )}
      <NewPullDialog open={opening} owner={owner} repo={repo} head={headRef} base={baseRef} onClose={() => setOpening(false)} onCreated={(i) => { setOpening(false); nav(pullPath(owner, repo, i.number)); }} />
    </div>
  );
}
