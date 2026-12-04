import { useEffect, useState } from "react";
import { BrowseError } from "../components/BrowseError";
import { DeleteReleaseDialog } from "../components/releases/DeleteReleaseDialog";
import { ReleaseAssets } from "../components/releases/ReleaseAssets";
import { ReleaseNotes } from "../components/releases/ReleaseNotes";
import { Alert } from "../components/ui/Alert";
import { Badge } from "../components/ui/Badge";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { ago, repoBase, short } from "../lib/browse";
import { releaseState, releasesApi, tagApi, tagWeb, type ReleaseJson } from "../lib/releases";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { Link } from "../router/Link";
import { RepoGate } from "./RepoGate";

/**
 * `/{owner}/{repo}/releases/tag/*` shows one Release: state, tag and target, notes, assets, source archives, Edit and Delete.
 * `/releases/latest` (no `tag`) resolves the Latest Release and replaces the URL with its tag page.
 */
export function ReleaseDetail({ owner, repo, tag }: { owner: string; repo: string; tag?: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <Body owner={owner} repo={repo} tag={tag} visibility={d.repo.visibility} />}</RepoGate>;
}

function Body({ owner, repo, tag, visibility }: { owner: string; repo: string; tag?: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const go = useNavigate();
  const user = useUser();
  const s = useApiGet<ReleaseJson>(`${releasesApi(owner, repo)}/${tag ? tagApi(tag) : "latest"}`);
  const [deleting, setDeleting] = useState(false);
  const r = s.data;
  useEffect(() => { if (!tag && r) go(`${base}/releases/tag/${tagWeb(r.tag)}`, { replace: true }); }, [tag, r, base, go]);
  const state = r && releaseState(r);
  return (
    <>
      <RepoHead owner={owner} repo={repo} tab="releases" visibility={visibility} />
      <div className="page">
        {s.loading && <p className="sub" role="status">Loading…</p>}
        {s.error && <BrowseError error={s.error} home={`${base}/releases`} />}
        {r && (
          <Card className="p-5">
            <div className="flex flex-wrap items-center gap-2">
              <h2 className="m-0 flex-1 font-mono text-lg font-semibold">{r.title || r.tag}</h2>
              {state !== "published" && <Badge variant={state === "draft" ? "warning" : state === "latest" ? "success" : "info"}>{state}</Badge>}
              {user && <Link to={`${base}/releases/edit/${tagWeb(r.tag)}`} className="no-underline"><Button size="sm" variant="outline">Edit</Button></Link>}
              {user && <Button size="sm" variant="destructive-outline" onClick={() => setDeleting(true)}>Delete</Button>}
            </div>
            <p className="mt-1 text-[13px] text-muted-foreground">
              {r.tag} at {r.target_ref || "(tag)"} {r.target_sha && <Link to={`${base}/commit/${r.target_sha}`} className="font-mono">{short(r.target_sha)}</Link>} · {r.author.slug} · {ago(r.published_at ?? r.created_at)}
            </p>
            {r.tag_missing && <Alert variant="warning">This Release's tag no longer exists.</Alert>}
            {r.tag_moved && <Alert variant="warning">The tag now points at a different commit than when this Release was published.</Alert>}
            {r.notes && <div className="my-4"><ReleaseNotes text={r.notes} owner={owner} repo={repo} /></div>}
            <h3 className="mb-2 mt-4 text-sm font-semibold">Assets</h3>
            <div className="rounded-md border border-border"><ReleaseAssets release={r} /></div>
          </Card>
        )}
      </div>
      <DeleteReleaseDialog owner={owner} repo={repo} tag={deleting && r ? r.tag : null} onClose={() => setDeleting(false)} onDeleted={() => go(`${base}/releases`)} />
    </>
  );
}
