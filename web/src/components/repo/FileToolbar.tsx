import { Icon } from "../../icons/Icon";
import { encodePath } from "../../lib/browse";
import { useNavigate } from "../../router/hooks";
import { Kbd } from "../Kbd";
import { PathCrumbs } from "../PathCrumbs";
import { toast } from "../toastBus";
import { Button } from "../ui/Button";
import { Segmented } from "../ui/Segmented";

/**
 * Toolbar of the file view and blame: ref button (`w`), path crumbs with a copy-path button, the Code | Blame switch, and Raw,
 * Permalink (the same file at the exact commit, `sha`), History (commits touching the path) and, for the file view, Download.
 * `mode` says which of Code / Blame is showing; `raw` is the raw URL.
 */
export function FileToolbar({ base, repo, refName, sha, path, mode, raw }: { base: string; repo: string; refName: string; sha: string; path: string; mode: "code" | "blame"; raw: string }) {
  const nav = useNavigate();
  const enc = encodePath(path);
  const copy = () => navigator.clipboard?.writeText(path).then(() => toast("Copied path"), () => toast("Could not copy", "error"));
  return (
    <div className="mb-3 flex flex-wrap items-center gap-2">
      <Button variant="outline" size="sm" onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "w" }))}><Icon name="branch" size={14} />{refName}<Kbd>w</Kbd></Button>
      <PathCrumbs base={base} repo={repo} refName={refName} path={path} />
      <button type="button" onClick={copy} aria-label="Copy path" className="cursor-pointer rounded-md p-1 text-muted-foreground hover:bg-accent"><Icon name="copy" size={14} /></button>
      <span className="flex-1" />
      <Segmented label="File view" value={mode} onChange={(v) => nav(`${base}/${v === "blame" ? "blame" : "blob"}/${refName}/${enc}`)} options={[{ value: "code", label: "Code" }, { value: "blame", label: "Blame" }]} />
      <a className="btn sm" href={raw}>Raw</a>
      <a className="btn sm" href={`${base}/blob/${sha}/${enc}`}>Permalink</a>
      <a className="btn sm" href={`${base}/commits/${refName}?path=${encodeURIComponent(path)}`}>History</a>
      {mode === "code" && <a className="btn sm" href={`${raw}?download=1`}>Download</a>}
    </div>
  );
}
