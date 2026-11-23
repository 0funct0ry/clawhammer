import { ago, encodePath, type TreeEntry } from "../lib/browse";
import { Link } from "../router/Link";

const Folder = () => <svg width="15" height="15" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 6h7l2 2h9v11H3z" fill="var(--primary)" opacity=".85" /></svg>;
const File = () => <svg width="15" height="15" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 3h8l4 4v14H6z" fill="none" stroke="var(--muted-foreground)" strokeWidth="1.6" /></svg>;

/**
 * Directory listing (mockup `.tree`): folder/file icon, name, last-commit subject and age per entry.
 * Rows carry `data-row` so `j`/`k`/`o` work. `dir` is the listed directory ("" for the root); a ".."
 * row leads to the parent when `dir` is set.
 */
export function TreeTable({ entries, base, refName, dir }: { entries: TreeEntry[]; base: string; refName: string; dir: string }) {
  const at = (name: string) => [dir, name].filter(Boolean).join("/");
  const parent = dir.split("/").slice(0, -1).join("/");
  return (
    <div className="tree">
      {dir && <Link data-row="" to={parent ? `${base}/tree/${refName}/${encodePath(parent)}` : `${base}/tree/${refName}`}><Folder /><span>..</span></Link>}
      {entries.map((e) => (
        <Link key={e.name} data-row="" to={`${base}/${e.type === "tree" ? "tree" : "blob"}/${refName}/${encodePath(at(e.name))}`}>
          {e.type === "tree" ? <Folder /> : <File />}
          <span>{e.name}</span>
          <span className="msg">{e.commit?.subject ?? ""}</span>
          <span className="age">{e.commit ? ago(e.commit.when) : ""}</span>
        </Link>
      ))}
    </div>
  );
}
