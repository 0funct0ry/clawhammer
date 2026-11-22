import { useState } from "react";
import type { FileDoc } from "../lib/browse";
import { useKey } from "../lib/useKey";
import { Button } from "./Button";
import { Chip } from "./Chip";
import { FileDiffView } from "./FileDiffView";

/**
 * A changed-files section: summary line, Unified/Split and Ignore-whitespace toggles, the file
 * list and one `FileDiffView` per file. `loadFile(path)` fetches a single file's hunks for diffs
 * the server withheld (large-diff thresholds). `[` and `]` jump to the previous/next file.
 */
export function DiffFiles({ files, ignoreWs, onIgnoreWs, loadFile }: {
  files: FileDoc[]; ignoreWs: boolean; onIgnoreWs: (v: boolean) => void; loadFile: (path: string) => Promise<FileDoc | undefined>;
}) {
  const [split, setSplit] = useState(false);
  const [viewed, setViewed] = useState<Record<string, boolean>>({});
  const [loaded, setLoaded] = useState<Record<string, FileDoc>>({});
  const [cur, setCur] = useState(0);
  const go = (d: number) => {
    const n = Math.min(Math.max(cur + d, 0), files.length - 1);
    setCur(n);
    document.getElementById(`file-${files[n]?.path}`)?.scrollIntoView?.({ block: "start" });
  };
  useKey("]", () => go(1), files.length > 0);
  useKey("[", () => go(-1), files.length > 0);
  const add = files.reduce((a, f) => a + f.added, 0), del = files.reduce((a, f) => a + f.deleted, 0);
  return (
    <section aria-label="Changed files">
      <div className="row" style={{ marginBottom: 10 }}>
        <b>{files.length} changed file{files.length === 1 ? "" : "s"}</b>
        <Chip tone="ok">+{add}</Chip><Chip tone="err">−{del}</Chip>
        <span style={{ flex: 1 }} />
        <Button sm variant={ignoreWs ? "pri" : "default"} aria-pressed={ignoreWs} onClick={() => onIgnoreWs(!ignoreWs)}>Ignore whitespace</Button>
        <Button sm variant={split ? "default" : "pri"} aria-pressed={!split} onClick={() => setSplit(false)}>Unified</Button>
        <Button sm variant={split ? "pri" : "default"} aria-pressed={split} onClick={() => setSplit(true)}>Split</Button>
      </div>
      {files.map((f) => {
        const file = loaded[f.path] ?? f;
        return (
          <FileDiffView key={f.path} file={file} split={split} viewed={viewed[f.path]} onViewed={(v) => setViewed((s) => ({ ...s, [f.path]: v }))}
            onLoad={() => { void loadFile(f.path).then((d) => d && setLoaded((s) => ({ ...s, [f.path]: { ...d, lazy: false } }))); }} />
        );
      })}
      {files.length === 0 && <p className="hint">No changes.</p>}
    </section>
  );
}
