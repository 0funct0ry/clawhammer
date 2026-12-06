import { useLeases } from "../lib/useLeases";
import { useState } from "react";
import { BrowseError } from "../components/BrowseError";
import { BranchTable } from "../components/repo/BranchTable";
import { DeletedBranches, type TrashedBranch } from "../components/repo/DeletedBranches";
import { DeleteBranchDialog } from "../components/repo/DeleteBranchDialog";
import { NewBranchDialog } from "../components/repo/NewBranchDialog";
import { RenameBranchDialog } from "../components/repo/RenameBranchDialog";
import { Badge } from "../components/ui/Badge";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { Input } from "../components/ui/Input";
import { Tabs } from "../components/ui/Tabs";
import { Icon } from "../icons/Icon";
import { ago, repoApi, repoBase, short, type RefDoc } from "../lib/browse";
import { releasesApi, tagWeb, type ReleaseJson } from "../lib/releases";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { RepoGate } from "./RepoGate";

const STALE_DAYS = 90;
const stale = (r: RefDoc) => !!r.commit && Date.now() - new Date(r.commit.when).getTime() > STALE_DAYS * 86400_000;

/**
 * Branches (mockup Branches) or Tags (`kind`) of a Repository. Branches: Overview / Active / Stale tabs, search, the default-branch
 * card, the branch table with Rename and Delete (protection rules are enforced by the server), New branch and a Deleted branches
 * card to restore within 30 days. Tags live under the Releases tab and offer zip and tar.gz downloads.
 */
export function RepoBranches({ owner, repo, kind = "branches" }: { owner: string; repo: string; kind?: "branches" | "tags" }) {
  return (
    <RepoGate owner={owner} repo={repo}>
      {(d) => kind === "tags" ? <TagsBody owner={owner} repo={repo} visibility={d.repo.visibility} /> : <BranchesBody owner={owner} repo={repo} def={d.repo.default_branch} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function BranchesBody({ owner, repo, def, visibility }: { owner: string; repo: string; def: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const user = useUser();
  const { leases } = useLeases(owner, repo);
  const [tick, setTick] = useState(0);
  const [tab, setTab] = useState("overview");
  const [q, setQ] = useState("");
  const [creating, setCreating] = useState(false);
  const [renaming, setRenaming] = useState<string | null>(null);
  const [deleting, setDeleting] = useState<string | null>(null);
  const refresh = () => { setCreating(false); setRenaming(null); setDeleting(null); setTick((n) => n + 1); };
  const s = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/branches?v=${tick}`);
  const trash = useApiGet<{ branches: TrashedBranch[] }>(user ? `${repoApi(owner, repo)}/branches/trash?v=${tick}` : null);
  const all = s.data?.items ?? [];
  const dflt = all.find((r) => r.default);
  const others = all.filter((r) => !r.default && r.name.toLowerCase().includes(q.toLowerCase()) && (tab === "overview" || (tab === "stale") === stale(r)));
  return (
    <>
      <RepoHead owner={owner} repo={repo} tab="code" visibility={visibility} />
      <div className="page">
        <div className="mb-3 flex flex-wrap items-center gap-2">
          <h2 className="m-0 flex-1 text-base font-semibold">Branches</h2>
          <Input aria-label="Search branches" placeholder="Search branches…" value={q} onChange={(e) => setQ(e.target.value)} className="w-56" />
          {user && <Button size="sm" onClick={() => setCreating(true)}><Icon name="plus" size={14} /> New branch</Button>}
        </div>
        <Tabs label="Branch filters" value={tab} onChange={setTab} tabs={[{ id: "overview", label: "Overview" }, { id: "active", label: "Active" }, { id: "stale", label: "Stale" }]} />
        {s.loading && !s.data && <p className="sub" role="status">Loading…</p>}
        {s.error && <BrowseError error={s.error} home={base} />}
        {s.data && (
          <div role="tabpanel" aria-labelledby={`tab-${tab}`} className="mt-4">
            {dflt && tab === "overview" && (
              <Card className="mb-4 flex flex-wrap items-center gap-3 p-4">
                <Icon name="branch" size={16} /><Link to={`${base}/tree/${dflt.name}`} className="font-mono font-semibold">{dflt.name}</Link>
                <Badge variant="default">default</Badge>{dflt.protected && <Badge variant="warning">protected</Badge>}
                {dflt.commit && <span className="text-muted-foreground">{dflt.commit.author} · {ago(dflt.commit.when)} · <Link to={`${base}/commit/${dflt.sha}`} className="font-mono">{short(dflt.sha)}</Link></span>}
              </Card>
            )}
            <Card><BranchTable base={base} def={def} rows={others} leases={leases} canWrite={!!user} onRename={setRenaming} onDelete={setDeleting} /></Card>
            <DeletedBranches owner={owner} repo={repo} items={trash.data?.branches ?? []} onRestored={refresh} />
          </div>
        )}
      </div>
      <NewBranchDialog owner={owner} repo={repo} from={def} open={creating} onClose={() => setCreating(false)} onCreated={refresh} />
      <RenameBranchDialog key={renaming ?? "r"} owner={owner} repo={repo} branch={renaming} onClose={() => setRenaming(null)} onRenamed={refresh} />
      <DeleteBranchDialog owner={owner} repo={repo} branch={deleting} onClose={() => setDeleting(null)} onDeleted={refresh} />
    </>
  );
}

function TagsBody({ owner, repo, visibility }: { owner: string; repo: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const s = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/tags`);
  const rel = useApiGet<{ items: ReleaseJson[] }>(`${releasesApi(owner, repo)}?limit=100`);
  const releaseOf = new Map((rel.data?.items ?? []).map((r) => [r.tag, r]));
  const user = useUser();
  const dl = (name: string, ext: string) => `/api/v1${repoApi(owner, repo)}/archive/${name.split("/").map(encodeURIComponent).join("/")}.${ext}`;
  return (
    <>
      <RepoHead owner={owner} repo={repo} tab="releases" visibility={visibility} />
      <div className="page">
        <div className="mb-3 flex items-center gap-3">
          <nav aria-label="Releases and tags" className="inline-flex rounded-md bg-muted p-0.5 text-xs font-semibold">
            <Link to={`${base}/releases`} className="rounded px-3 py-1 text-muted-foreground no-underline">Releases</Link>
            <Link to={`${base}/tags`} aria-current="page" className="rounded bg-card px-3 py-1 text-foreground no-underline shadow-sm">Tags</Link>
          </nav>
        </div>
        {s.loading && <p className="sub" role="status">Loading…</p>}
        {s.error && <BrowseError error={s.error} home={base} />}
        {s.data && (s.data.items.length === 0 ? <Card className="p-6 text-muted-foreground">No tags yet. Push one with git push origin &lt;tag&gt;.</Card> : (
          <Card>
            <ul className="m-0 list-none p-0">
              {s.data.items.map((t) => (
                <li key={t.name} className="flex flex-wrap items-center gap-3 border-b border-border-subtle px-4 py-2.5 last:border-0">
                  <Icon name="tag" size={14} /><Link to={`${base}/tree/${t.name}`} className="font-mono font-semibold">{t.name}</Link>
                  {t.commit && <span className="flex-1 text-muted-foreground">{t.commit.subject}, {ago(t.commit.when)} · <Link to={`${base}/commit/${t.sha}`} className="font-mono">{short(t.sha)}</Link></span>}
                  {releaseOf.has(t.name)
                    ? <Link to={`${base}/releases/tag/${tagWeb(t.name)}`} className="text-[13px]">Release notes</Link>
                    : user && <Link to={`${base}/releases/new?tag=${encodeURIComponent(t.name)}`} className="text-[13px]">Create release</Link>}
                  <a href={dl(t.name, "zip")} download className="text-[13px]">zip</a><a href={dl(t.name, "tar.gz")} download className="text-[13px]">tar.gz</a>
                </li>
              ))}
            </ul>
          </Card>
        ))}
      </div>
    </>
  );
}
