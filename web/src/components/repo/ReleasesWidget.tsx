import { ago, repoBase } from "../../lib/browse";
import { tagWeb, type ReleaseJson } from "../../lib/releases";
import { releasesApi } from "../../lib/releases";
import { useApiGet } from "../../lib/useApiGet";
import { Link } from "../../router/Link";
import { Badge } from "../ui/Badge";

/**
 * Code-tab sidebar "Releases" section: the Latest Release (tag, "Latest" badge, age) with the total count linking to the
 * Releases tab, or "No releases published" when there is none. Renders nothing while loading or when the feature is off.
 */
export function ReleasesWidget({ owner, repo, count }: { owner: string; repo: string; count: number }) {
  const base = repoBase(owner, repo);
  const s = useApiGet<ReleaseJson>(`${releasesApi(owner, repo)}/latest`);
  if (s.loading || (s.error && s.error.status !== 404)) return null;
  return (
    <section aria-label="Releases">
      <h5>Releases {count > 0 && <Badge variant="secondary">{count}</Badge>}</h5>
      {s.data ? (
        <p className="m-0 text-[13px]">
          <Link to={`${base}/releases/tag/${tagWeb(s.data.tag)}`} className="font-mono font-semibold">{s.data.tag}</Link> <Badge variant="success">Latest</Badge>
          <span className="block text-muted-foreground">{ago(s.data.published_at ?? s.data.created_at)} · <Link to={`${base}/releases`}>View all releases</Link></span>
        </p>
      ) : <p className="m-0 text-[13px] text-muted-foreground">No releases published</p>}
    </section>
  );
}
