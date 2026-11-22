import { AgentContextCard } from "../components/AgentContextCard";
import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { Kbd } from "../components/Kbd";
import { Markdown } from "../components/Markdown";
import { PathCrumbs } from "../components/PathCrumbs";
import { TreeTable } from "../components/TreeTable";
import { Icon } from "../icons/Icon";
import { ago, encodePath, humanSize, repoApi, repoBase, short, type TreeDoc } from "../lib/browse";
import type { RepoResponse } from "../lib/repos";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { ClonePopover } from "./ClonePopover";

/**
 * Directory view of a non-empty Repository (SPEC §8.1): ref button (`w`), file finder (`t`), clone
 * popover, last-commit header, the listing with lazily loaded last commits, the README and, at the
 * root, the About and Agent context sidebar.
 */
export function RepoTree({ data, rest }: { data: RepoResponse; rest: string }) {
  const { repo, clone } = data;
  const base = repoBase(repo.owner, repo.name);
  const s = useApiGet<TreeDoc>(`${repoApi(repo.owner, repo.name)}/tree/${encodePath(rest)}`);
  const doc = s.data;
  return (
    <div className="page">
      <RepoHead owner={repo.owner} repo={repo.name} tab="code" visibility={repo.visibility} />
      {s.loading && <p className="sub" role="status">Loading…</p>}
      {s.error && <BrowseError error={s.error} home={base} />}
      {doc && (
        <>
          <div className="row" style={{ marginBottom: 12 }}>
            <Button onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "w" }))}><Icon name="branch" size={14} />{doc.ref}<Kbd>w</Kbd></Button>
            <Link to={`${base}/branches`} className="hint">Branches and tags</Link>
            <PathCrumbs base={base} repo={repo.name} refName={doc.ref} path={doc.path} />
            <span style={{ flex: 1 }} />
            <Button onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "t" }))}>Go to file<Kbd>t</Kbd></Button>
            <ClonePopover clone={clone} />
          </div>
          <div className="grid2">
            <div>
              <Box plain title={doc.head ? <><Avatar who={doc.head.author} sm /><b>{doc.head.author}</b><Link to={`${base}/commit/${doc.head.sha}`} className="hint">{doc.head.subject}</Link></> : undefined}
                right={doc.head ? <><Link to={`${base}/commit/${doc.head.sha}`}><code>{short(doc.head.sha)}</code></Link>, {ago(doc.head.when)}, <Link to={`${base}/commits/${doc.ref}`}>History</Link></> : undefined}>
                <TreeTable entries={doc.entries} base={base} refName={doc.ref} dir={doc.path} />
                {doc.entries.length === 0 && <p className="hint" style={{ padding: 12 }}>This directory is empty.</p>}
              </Box>
              {doc.readme && <Box title={doc.readme.path} style={{ marginTop: 14 }}><Markdown html={doc.readme.html} /></Box>}
            </div>
            <aside className="side">
              <section><h5>About</h5><p style={{ margin: "0 0 8px" }}>{repo.description || "No description."}</p>
                <div className="row hint" style={{ flexWrap: "wrap", gap: 6 }}><Chip>{repo.visibility}</Chip><Chip>{humanSize(repo.size_bytes)}</Chip></div></section>
              {doc.agents && <section><h5>Agent context</h5><AgentContextCard card={doc.agents} base={base} refName={doc.ref} /></section>}
            </aside>
          </div>
        </>
      )}
    </div>
  );
}
