import { useState } from "react";
import { BrowseError } from "../components/BrowseError";
import { ReleaseCard } from "../components/releases/ReleaseCard";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { Icon } from "../icons/Icon";
import { api, ApiError } from "../lib/api";
import { repoBase } from "../lib/browse";
import { releasesApi, type ReleaseJson } from "../lib/releases";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { RepoGate } from "./RepoGate";

type Page = { items: ReleaseJson[]; next_cursor: string };

/**
 * `/{owner}/{repo}/releases`: the Releases of a Repository, drafts first for writers, with a Releases/Tags switch, an RSS
 * link, "Draft a new release" and Load more. A hidden draft is indistinguishable from a missing one for readers.
 */
export function Releases({ owner, repo }: { owner: string; repo: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <Body owner={owner} repo={repo} visibility={d.repo.visibility} />}</RepoGate>;
}

function Body({ owner, repo, visibility }: { owner: string; repo: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const user = useUser();
  const first = useApiGet<Page>(`${releasesApi(owner, repo)}?limit=20`);
  const [more, setMore] = useState<ReleaseJson[]>([]);
  const [cursor, setCursor] = useState<string | null>(null);
  const [err, setErr] = useState<ApiError>();
  const items = [...(first.data?.items ?? []), ...more];
  const next = cursor ?? first.data?.next_cursor ?? "";
  const load = async () => {
    try { const p = await api<Page>("GET", `${releasesApi(owner, repo)}?limit=20&cursor=${encodeURIComponent(next)}`); setMore((m) => [...m, ...p.items]); setCursor(p.next_cursor); }
    catch (e) { if (e instanceof ApiError) setErr(e); }
  };
  return (
    <>
      <RepoHead owner={owner} repo={repo} tab="releases" visibility={visibility} />
      <div className="page">
        <div className="mb-3 flex flex-wrap items-center gap-3">
          <nav aria-label="Releases and tags" className="inline-flex rounded-md bg-muted p-0.5 text-xs font-semibold">
            <Link to={`${base}/releases`} aria-current="page" className="rounded bg-card px-3 py-1 text-foreground no-underline shadow-sm">Releases</Link>
            <Link to={`${base}/tags`} className="rounded px-3 py-1 text-muted-foreground no-underline">Tags</Link>
          </nav>
          <span className="flex-1" />
          <a href={`${base}/releases.atom`} className="inline-flex items-center gap-1 text-[13px]"><Icon name="rss" size={14} /> RSS</a>
          {user && <Link to={`${base}/releases/new`} className="no-underline"><Button size="sm"><Icon name="plus" size={14} /> Draft a new release</Button></Link>}
        </div>
        {first.loading && <p className="sub" role="status">Loading…</p>}
        {first.error && <BrowseError error={first.error} home={base} />}
        {err && <p role="alert" className="text-destructive">{err.message}</p>}
        {first.data && items.length === 0 && <Card className="p-6 text-muted-foreground">No Releases yet. A Release is published from a tag, with notes and downloadable assets.</Card>}
        {items.map((r) => <ReleaseCard key={r.id} owner={owner} repo={repo} release={r} canWrite={!!user} />)}
        {next && <Button variant="outline" onClick={() => void load()}>Load more</Button>}
      </div>
    </>
  );
}
