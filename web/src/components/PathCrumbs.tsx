import { encodePath } from "../lib/browse";
import { Link } from "../router/Link";

/** `repo / dir / dir / file` breadcrumbs for a path at a ref; the last segment is plain bold text. */
export function PathCrumbs({ base, repo, refName, path }: { base: string; repo: string; refName: string; path: string }) {
  const segs = path.split("/").filter(Boolean);
  return (
    <span className="crumbs" style={{ margin: 0 }}>
      {segs.length ? <Link to={`${base}/tree/${refName}`}>{repo}</Link> : <b>{repo}</b>}
      {segs.map((s, i) => (
        <span key={i}>/{i < segs.length - 1 ? <Link to={`${base}/tree/${refName}/${encodePath(segs.slice(0, i + 1).join("/"))}`}>{s}</Link> : <b>{s}</b>}</span>
      ))}
    </span>
  );
}
