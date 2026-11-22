import { Fragment } from "react";
import type { DiffLine, FileDoc, Hunk } from "../lib/browse";
import { Button } from "./Button";
import { Chip } from "./Chip";

const hdr = (h: Hunk) => `@@ -${h.old_start},${h.old_lines} +${h.new_start},${h.new_lines} @@`;

/** Pair deletions with the additions that follow them so split view lines up replaced text. */
function pairs(lines: DiffLine[]): [DiffLine | undefined, DiffLine | undefined][] {
  const out: [DiffLine | undefined, DiffLine | undefined][] = [];
  for (let i = 0; i < lines.length; ) {
    if (lines[i].kind === " ") { out.push([lines[i], lines[i]]); i++; continue; }
    const dels: DiffLine[] = [], adds: DiffLine[] = [];
    while (i < lines.length && lines[i].kind === "-") dels.push(lines[i++]);
    while (i < lines.length && lines[i].kind === "+") adds.push(lines[i++]);
    for (let k = 0; k < Math.max(dels.length, adds.length); k++) out.push([dels[k], adds[k]]);
  }
  return out;
}

/**
 * One file of a real diff from the server (`FileDoc`): sticky header with status, rename source,
 * +/− counts and a Viewed checkbox, then hunks in unified or `split` layout. Binary files show a
 * placeholder; files whose hunks were withheld (`lazy`, SPEC §8.2 large-diff thresholds) show a
 * "Load diff" button that calls `onLoad`.
 */
export function FileDiffView({ file, split = false, viewed, onViewed, onLoad }: {
  file: FileDoc; split?: boolean; viewed?: boolean; onViewed?: (v: boolean) => void; onLoad?: () => void;
}) {
  const status = { A: "added", M: "", D: "deleted", R: "renamed" }[file.status];
  return (
    <div className={`box diff${split ? " split" : ""}`} style={{ overflow: "hidden", marginBottom: 14 }} aria-label={file.path} id={`file-${file.path}`}>
      <div className="fh">
        <input type="checkbox" title="Viewed" aria-label={`Viewed ${file.path}`} checked={viewed ?? false} onChange={(e) => onViewed?.(e.target.checked)} />
        <code>{file.old_path ? `${file.old_path} → ${file.path}` : file.path}</code>
        {status && <Chip>{status}</Chip>}
        <Chip tone="ok">+{file.added}</Chip><Chip tone="err">−{file.deleted}</Chip>
      </div>
      {file.binary && <p className="hint" style={{ padding: 12 }}>Binary file not shown.</p>}
      {!file.binary && !file.hunks?.length && file.lazy && (
        <div style={{ padding: 12 }}><Button sm onClick={onLoad}>Load diff</Button> <span className="hint">Large change: loaded on demand.</span></div>
      )}
      {!file.binary && !file.hunks?.length && !file.lazy && <p className="hint" style={{ padding: 12 }}>No content changes{file.status === "R" ? " (pure rename)" : ""}.</p>}
      {!!file.hunks?.length && (
        <table>
          <tbody>
            {file.hunks.map((h, hi) => (
              <Fragment key={hi}>
                <tr className="h"><td className="ln" /><td className="ln" />{split && <><td /><td /></>}<td colSpan={split ? 1 : 1}>{hdr(h)}</td></tr>
                {split
                  ? pairs(h.lines).map(([l, r], i) => (
                    <tr key={i}>
                      <td className="ln">{l?.kind === "-" || l?.kind === " " ? l.old : ""}</td>
                      <td className={l?.kind === "-" ? "d" : ""}>{l ? l.text : ""}</td>
                      <td className="ln">{r?.kind === "+" || r?.kind === " " ? r.new : ""}</td>
                      <td className={r?.kind === "+" ? "a" : ""}>{r ? r.text : ""}</td>
                    </tr>
                  ))
                  : h.lines.map((l, i) => (
                    <tr key={i} className={l.kind === "+" ? "a" : l.kind === "-" ? "d" : ""} data-kind={l.kind}>
                      <td className="ln">{l.old ?? ""}</td><td className="ln">{l.new ?? ""}</td>
                      <td>{l.kind}{l.text}</td>
                    </tr>
                  ))}
              </Fragment>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
