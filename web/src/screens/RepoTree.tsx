import { lazy, Suspense } from "react";
import { AgentContextCard } from "../components/AgentContextCard";
import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Button } from "../components/Button";
import { Kbd } from "../components/Kbd";
import { PathCrumbs } from "../components/PathCrumbs";
import { TreeTable } from "../components/TreeTable";
import { Icon } from "../icons/Icon";
import { AboutCard } from "../components/repo/AboutCard";
import { AddFileMenu } from "../components/repo/AddFileMenu";
import { CodeMenu } from "../components/repo/CodeMenu";
import { ReadmeCard } from "../components/repo/ReadmeCard";
import { SummaryBar } from "../components/repo/SummaryBar";
import type { LangStat } from "../components/repo/LanguagesBar";
import { ago, encodePath, repoApi, repoBase, short, type TreeDoc } from "../lib/browse";
import { useUser } from "../lib/session";
import type { RepoResponse } from "../lib/repos";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";

const ReleasesWidget = lazy(() => import("../components/repo/ReleasesWidget").then((m) => ({ default: m.ReleasesWidget })));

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
  const user = useUser();
  const atRoot = doc ? doc.path === "" : false;
  const langs = useApiGet<{ languages: LangStat[] }>(atRoot ? `${repoApi(repo.owner, repo.name)}/languages` : null);
  return (
    <div className="page">
      <RepoHead owner={repo.owner} repo={repo.name} tab="code" visibility={repo.visibility} />
      {s.loading && <p className="sub" role="status">Loading…</p>}
      {s.error && <BrowseError error={s.error} home={base} />}
      {doc && (
        <>
          <div className="row flex-wrap" style={{ marginBottom: 12 }}>
            <Button onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "w" }))}><Icon name="branch" size={14} />{doc.ref}<Kbd>w</Kbd></Button>
            <Link to={`${base}/branches`} className="hint">Branches and tags</Link>
            <PathCrumbs base={base} repo={repo.name} refName={doc.ref} path={doc.path} />
            <span style={{ flex: 1 }} />
            <Button onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "t" }))}>Go to file<Kbd>t</Kbd></Button>
            {user && !repo.is_archived && !/^[0-9a-f]{40}$/.test(doc.ref) && <AddFileMenu base={base} refName={doc.ref} dir={doc.path} />}
            <CodeMenu owner={repo.owner} repo={repo.name} refName={doc.ref} clone={clone} />
          </div>
          {atRoot && <SummaryBar base={base} refName={doc.ref} stats={data.stats} size={repo.size_bytes} />}
          <div className="grid2">
            <div>
              <Box plain title={doc.head ? <><Avatar who={doc.head.author} sm /><b>{doc.head.author}</b><Link to={`${base}/commit/${doc.head.sha}`} className="hint">{doc.head.subject}</Link></> : undefined}
                right={doc.head ? <><Link to={`${base}/commit/${doc.head.sha}`}><code>{short(doc.head.sha)}</code></Link>, {ago(doc.head.when)}, <Link to={`${base}/commits/${doc.ref}`}>History</Link></> : undefined}>
                <TreeTable entries={doc.entries} base={base} refName={doc.ref} dir={doc.path} />
                {doc.entries.length === 0 && <p className="hint" style={{ padding: 12 }}>This directory is empty.</p>}
              </Box>
              {doc.readme && <ReadmeCard owner={repo.owner} repo={repo.name} refName={doc.ref} readme={doc.readme} files={atRoot ? doc.entries.filter((e) => e.type !== "tree").map((e) => e.name) : []} />}
            </div>
            <aside className="side">
              <AboutCard repo={repo} social={data.social} languages={langs.data?.languages ?? []} canEdit={!!user} />
              {data.features?.releases !== false && <Suspense fallback={null}><ReleasesWidget owner={repo.owner} repo={repo.name} count={data.counts?.releases ?? 0} /></Suspense>}
              {doc.agents && <section><h5>Agent context</h5><AgentContextCard card={doc.agents} base={base} refName={doc.ref} /></section>}
            </aside>
          </div>
        </>
      )}
    </div>
  );
}
