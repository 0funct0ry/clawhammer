import type { FileDoc } from "../lib/browse";

/**
 * Sidebar list of the files a Pull Request changes: status letter, path (renames show the new path),
 * +/− counts and a check mark once the file is marked Viewed. Clicking a row scrolls to that file's
 * diff (`#file-<path>`); the diff itself renders in `DiffFiles`.
 */
export function PullFileTree({ files, viewed = {}, owners = {} }: { files: FileDoc[]; viewed?: Record<string, boolean>; owners?: Record<string, string[]> }) {
  const go = (p: string) => document.getElementById(`file-${p}`)?.scrollIntoView?.({ block: "start" });
  return (
    <nav aria-label="Changed files" className="ftree">
      {files.map((f) => (
        <button type="button" key={f.path} className="linklike" style={{ display: "flex", gap: 6, width: "100%", textAlign: "left", padding: "3px 0" }} onClick={() => go(f.path)}>
          <span aria-hidden="true">{viewed[f.path] ? "✓" : f.status}</span>
          <code style={{ flex: 1, overflow: "hidden", textOverflow: "ellipsis" }}>{f.path}</code>
          {owners[f.path]?.length ? <span className="hint" title={`Owned by ${owners[f.path].map((o) => `@${o}`).join(", ")}`} aria-label="Has code owners">◈</span> : null}
          <span className="hint">+{f.added} −{f.deleted}</span>
        </button>
      ))}
      {files.length === 0 && <p className="hint">No files.</p>}
    </nav>
  );
}
