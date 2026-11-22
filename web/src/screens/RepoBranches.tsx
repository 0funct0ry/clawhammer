import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Chip } from "../components/Chip";
import { Table } from "../components/Table";
import { ago, repoApi, repoBase, short, type RefDoc } from "../lib/browse";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { RepoBranchesMock } from "./RepoBranchesMock";
import { RepoGate } from "./RepoGate";

/** Branches (ahead/behind the default branch) or tags (`kind`) of a Repository, each linking to its tree and, for branches, to a compare view. */
export function RepoBranches({ owner, repo, kind = "branches" }: { owner: string; repo: string; kind?: "branches" | "tags" }) {
  return (
    <RepoGate owner={owner} repo={repo} mock={<RepoBranchesMock owner={owner} repo={repo} />}>
      {(d) => <RefsBody owner={owner} repo={repo} kind={kind} def={d.repo.default_branch} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function RefsBody({ owner, repo, kind, def, visibility }: { owner: string; repo: string; kind: "branches" | "tags"; def: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const s = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/${kind}`);
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" visibility={visibility} />
      <div className="row" style={{ marginBottom: 10 }}>
        <Link to={`${base}/branches`} className={kind === "branches" ? "chip blue" : "chip"}>Branches</Link>
        <Link to={`${base}/tags`} className={kind === "tags" ? "chip blue" : "chip"}>Tags</Link>
      </div>
      {s.loading && <p className="sub" role="status">Loading…</p>}
      {s.error && <BrowseError error={s.error} home={base} />}
      {s.data && (
        <Box title={kind === "branches" ? "Branches" : "Tags"} right={s.data.items.length}>
          {s.data.items.length === 0 ? <p className="hint" style={{ padding: 12 }}>{kind === "tags" ? "No tags yet. Push one with git push origin <tag>." : "No branches yet."}</p> : (
            <Table rows={s.data.items} columns={[
              { key: "n", header: kind === "branches" ? "Branch" : "Tag", render: (r) => <><Link to={`${base}/tree/${r.name}`}><code>{r.name}</code></Link> {r.default && <Chip tone="blue">default</Chip>} {r.protected && <Chip tone="bronze">protected</Chip>}</> },
              { key: "c", header: "Last commit", render: (r) => r.commit ? <><Link to={`${base}/commit/${r.sha}`}><code>{short(r.sha)}</code></Link> <span className="hint">{r.commit.subject}, {ago(r.commit.when)}</span></> : "" },
              ...(kind === "branches" ? [{ key: "a", header: `Ahead / behind ${def}`, render: (r: RefDoc) => r.default ? "" : <Link to={`${base}/compare/${def}...${r.name}`}>{r.ahead} / {r.behind}</Link> }] : []),
            ]} />
          )}
        </Box>
      )}
    </div>
  );
}
