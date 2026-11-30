import { Fragment, useState, type ReactNode } from "react";
import { DropdownMenu } from "./ui/DropdownMenu";
import { toast } from "./toastBus";
import type { DiffLine, FileDoc, Hunk } from "../lib/browse";
import { Button } from "./Button";
import { threadsAt, type Thread } from "../lib/reviews";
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

/** Where an inline comment is being written: the last line of the range on one side of the file. */
export interface Anchor { side: "left" | "right"; line: number; start?: number }

/** The lines of the right (new) side or left (old) side that the diff shows for a range, for suggestion previews. */
export function rangeText(file: FileDoc, side: "left" | "right", start: number, end: number): string[] {
  const out: string[] = [];
  for (const h of file.hunks ?? []) for (const l of h.lines) {
    const n = side === "left" ? l.old : l.new;
    if (n !== undefined && n !== null && n >= start && n <= end && (side === "left" ? l.kind !== "+" : l.kind !== "-")) out.push(l.text);
  }
  return out;
}

/**
 * One file of a real diff from the server (`FileDoc`): sticky header with status, rename source,
 * +/− counts and a Viewed checkbox, then hunks in unified or `split` layout. Binary files show a
 * placeholder. Unified rows have separate old/new number columns and a +/− marker column, so the
 * code cell holds only the line text; files whose hunks were withheld (`lazy`, SPEC §8.2 large-diff thresholds) show a
 * "Load diff" button that calls `onLoad`.
 *
 * Review hooks (all optional): `onLineClick` turns line numbers into "Comment on line N" buttons (Shift
 * extends a range); `threads` are rendered under the line they end on by `renderThread`; `composer` with
 * `renderComposer` opens the inline composer under its anchor line; `owners` shows CODEOWNERS in the header; `annotate` / `banner` place failure findings (M15).
 */
export function FileDiffView({ file, split = false, viewed, onViewed, onLoad, owners, threads = [], renderThread, composer, renderComposer, onLineClick, annotate, banner }: {
  file: FileDoc; split?: boolean; viewed?: boolean; onViewed?: (v: boolean) => void; onLoad?: () => void;
  owners?: string[]; threads?: Thread[]; renderThread?: (t: Thread, original: string[]) => ReactNode;
  /** Failure annotations (M15): rows under a new-side line, and a banner under the header (findings outside the diff). */
  annotate?: (newLine: number) => ReactNode; banner?: ReactNode;
  composer?: Anchor | null; renderComposer?: (a: Anchor, selected: string[]) => ReactNode; onLineClick?: (line: number, side: "left" | "right", shift: boolean) => void;
}) {
  const span = 4;
  const [collapsed, setCollapsed] = useState(false);
  const num = (n: number | null | undefined, side: "left" | "right") => {
    if (n === undefined || n === null) return "";
    if (!onLineClick) return n;
    return <button type="button" className="linklike" style={{ font: "inherit", color: "inherit" }} aria-label={`Comment on line ${n}`} onClick={(e) => onLineClick(n, side, e.shiftKey)}>{n}</button>;
  };
  const below = (side: "left" | "right", line: number | null | undefined): ReactNode => {
    if (line === undefined || line === null) return null;
    const ts = threadsAt(threads, file.path, side, line);
    const open = composer && composer.side === side && composer.line === line;
    const note = side === "right" ? annotate?.(line) : null;
    if (!ts.length && !open && !note) return null;
    return (
      <tr><td colSpan={span} style={{ padding: 0, whiteSpace: "normal" }}>
        {note}
        {ts.map((t) => <Fragment key={t.root.id}>{renderThread?.(t, rangeText(file, "right", t.root.start_line || t.root.line, t.root.line))}</Fragment>)}
        {open && renderComposer?.(composer, rangeText(file, side, composer.start ?? composer.line, composer.line))}
      </td></tr>
    );
  };
  const status = { A: "added", M: "", D: "deleted", R: "renamed" }[file.status];
  return (
    <div className={`box diff${split ? " split" : ""}`} style={{ overflow: "hidden", marginBottom: 14 }} aria-label={file.path} id={`file-${file.path}`}>
      <div className="fh">
        <button type="button" aria-expanded={!collapsed} aria-label={`${collapsed ? "Expand" : "Collapse"} ${file.path}`} onClick={() => setCollapsed((c) => !c)} className="linklike" style={{ font: "inherit", color: "inherit" }}>{collapsed ? "▸" : "▾"}</button>
        <input type="checkbox" title="Viewed" aria-label={`Viewed ${file.path}`} checked={viewed ?? false} onChange={(e) => onViewed?.(e.target.checked)} />
        <code>{file.old_path ? `${file.old_path} → ${file.path}` : file.path}</code>
        {owners && owners.length > 0 && <span className="hint" title="CODEOWNERS">owner: {owners.map((o) => `@${o}`).join(", ")}</span>}
        {status && <Chip>{status}</Chip>}
        <Chip tone="ok">+{file.added}</Chip><Chip tone="err">−{file.deleted}</Chip>
        <DropdownMenu label={`Actions for ${file.path}`} align="end" triggerClassName="rounded-md px-1.5 hover:bg-accent" trigger={<span aria-hidden>⋯</span>}
          items={[{ label: "Copy path", onSelect: () => { void navigator.clipboard?.writeText(file.path).then(() => toast("Copied path")); } }, { label: viewed ? "Mark as not viewed" : "Mark as viewed", onSelect: () => onViewed?.(!viewed) }]} />
      </div>
      {!collapsed && <>
      {banner}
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
                <tr className="h"><td className="ln" /><td className="ln" /><td colSpan={2}>{hdr(h)}</td></tr>
                {split
                  ? pairs(h.lines).map(([l, r], i) => (
                    <Fragment key={i}>
                      <tr>
                        <td className="ln">{l?.kind === "-" ? num(l.old, "left") : l?.kind === " " ? (l.old ?? "") : ""}</td>
                        <td className={l?.kind === "-" ? "d" : ""}>{l ? l.text : ""}</td>
                        <td className="ln">{r?.kind === "+" || r?.kind === " " ? num(r.new, "right") : ""}</td>
                        <td className={r?.kind === "+" ? "a" : ""}>{r ? r.text : ""}</td>
                      </tr>
                      {l?.kind === "-" && below("left", l.old)}
                      {(r?.kind === "+" || r?.kind === " ") && below("right", r.new)}
                    </Fragment>
                  ))
                  : h.lines.map((l, i) => (
                    <Fragment key={i}>
                      <tr className={l.kind === "+" ? "a" : l.kind === "-" ? "d" : ""} data-kind={l.kind}>
                        <td className="ln">{l.kind === "-" ? num(l.old, "left") : (l.old ?? "")}</td><td className="ln">{l.kind === "-" ? "" : num(l.new, "right")}</td>
                        <td className="mk" aria-hidden="true">{l.kind === " " ? "" : l.kind}</td><td>{l.text}</td>
                      </tr>
                      {l.kind === "-" ? below("left", l.old) : below("right", l.new)}
                    </Fragment>
                  ))}
              </Fragment>
            ))}
          </tbody>
        </table>
      )}
      </>}
    </div>
  );
}
