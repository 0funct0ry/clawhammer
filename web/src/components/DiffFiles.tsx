import { useState, type ReactNode } from "react";
import type { FileDoc } from "../lib/browse";
import { useKey } from "../lib/useKey";
import { Button } from "./Button";
import { Chip } from "./Chip";
import type { Thread } from "../lib/reviews";
import { FileDiffView, type Anchor } from "./FileDiffView";

/** Review wiring for `DiffFiles`: CODEOWNERS per path, threads, the open composer and the line-click handler. */
export interface DiffReview {
  owners?: Record<string, string[]>; threads: Thread[];
  renderThread: (t: Thread, original: string[]) => ReactNode;
  composer: (Anchor & { path: string }) | null; renderComposer: (a: Anchor & { path: string }, selected: string[]) => ReactNode;
  onLineClick: (path: string, line: number, side: "left" | "right", shift: boolean) => void;
}

/**
 * A changed-files section: summary line, Unified/Split and Ignore-whitespace toggles, the file
 * list and one `FileDiffView` per file. `loadFile(path)` fetches a single file's hunks for diffs
 * the server withheld (large-diff thresholds). `[` and `]` jump to the previous/next file. With `review`,
 * line numbers open inline comments and threads render in the diff; `toolbar` adds controls (e.g. Review changes) to the summary line.
 */
export function DiffFiles({ files, ignoreWs, onIgnoreWs, loadFile, review, toolbar }: {
  files: FileDoc[]; ignoreWs: boolean; onIgnoreWs: (v: boolean) => void; loadFile: (path: string) => Promise<FileDoc | undefined>;
  review?: DiffReview; toolbar?: ReactNode;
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
      <div className="difftb">
        <span className="row grp"><b>{files.length} changed file{files.length === 1 ? "" : "s"}</b><Chip tone="ok">+{add}</Chip><Chip tone="err">−{del}</Chip></span>
        <span className="row grp">
          {toolbar}
          <Button sm variant={ignoreWs ? "pri" : "default"} aria-pressed={ignoreWs} onClick={() => onIgnoreWs(!ignoreWs)}>Ignore whitespace</Button>
          <span className="seg"><Button sm variant={split ? "default" : "pri"} aria-pressed={!split} onClick={() => setSplit(false)}>Unified</Button><Button sm variant={split ? "pri" : "default"} aria-pressed={split} onClick={() => setSplit(true)}>Split</Button></span>
        </span>
      </div>
      {files.map((f) => {
        const file = loaded[f.path] ?? f;
        return (
          <FileDiffView key={f.path} file={file} split={split} viewed={viewed[f.path]} onViewed={(v) => setViewed((s) => ({ ...s, [f.path]: v }))}
            owners={review?.owners?.[f.path]} threads={review?.threads.filter((t) => t.root.path === f.path)} renderThread={review?.renderThread}
            composer={review?.composer?.path === f.path ? review.composer : null} renderComposer={review ? (a, sel) => review.renderComposer({ ...a, path: f.path }, sel) : undefined}
            onLineClick={review ? (line, side, shift) => review.onLineClick(f.path, line, side, shift) : undefined}
            onLoad={() => { void loadFile(f.path).then((d) => d && setLoaded((s) => ({ ...s, [f.path]: { ...d, lazy: false } }))); }} />
        );
      })}
      {files.length === 0 && <p className="hint">No changes.</p>}
    </section>
  );
}
