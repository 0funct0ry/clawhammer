import { Fragment, type ReactNode } from "react";
import type { DiffRow } from "../lib/types";
import { Chip } from "./Chip";

/** Render `<w>…</w>` markers in mock diff text as word-level highlights. */
function words(t: string) {
  return t.split(/(<w>.*?<\/w>)/).map((s, i) => (s.startsWith("<w>") ? <span key={i} className="w">{s.slice(3, -4)}</span> : s));
}

/**
 * One file of a unified diff (mockup `.box.diff`): sticky file header with a
 * Viewed checkbox, +/− counts and an optional `owner`; rows tinted add/del/hunk.
 * `after(newNo)` injects review threads or failure annotations under a line.
 */
export function DiffView({ path, rows, adds, dels, owner, after, style, viewed, onViewed }: {
  path: string; rows: DiffRow[]; adds: number; dels: number; owner?: string; after?: (newNo: number | "") => ReactNode;
  style?: React.CSSProperties; viewed?: boolean; onViewed?: (v: boolean) => void;
}) {
  return (
    <div className="box diff" style={{ overflow: "hidden", ...style }} aria-label={path}>
      <div className="fh">
        <input type="checkbox" title="Viewed" aria-label={`Viewed ${path}`} checked={viewed} onChange={(e) => onViewed?.(e.target.checked)} />
        <code>{path}</code><Chip tone="ok">+{adds}</Chip><Chip tone="err">−{dels}</Chip>
        {owner && <span style={{ marginLeft: "auto" }} className="hint">owner: {owner}</span>}
      </div>
      <table>
        <tbody>
          {rows.map(([k, o, n, t], i) => (
            <Fragment key={i}>
              <tr className={k === "h" ? "h" : k === " " ? "" : k} data-kind={k}>
                <td className="ln">{o}</td><td className="ln">{n}</td>
                <td>{k === "a" ? "+" : k === "d" ? "-" : " "}{words(t)}</td>
              </tr>
              {after?.(n) && <tr><td colSpan={3}>{after(n)}</td></tr>}
            </Fragment>
          ))}
        </tbody>
      </table>
    </div>
  );
}
