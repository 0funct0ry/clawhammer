import { highlightLine, type Lang } from "../lib/highlight";

/**
 * Mockup `.code` table: line numbers, `id="L<n>"` anchors and `hl` lines tinted straw (from `#L15`
 * links). Source is either `code` (client-side tokens for Go/YAML/TOML, used by mock screens) or
 * `htmlLines`, the server's chroma-highlighted spans, one escaped HTML string per line. Clicking a line
 * number calls `onLine(n, shiftKey)` so the screen can update the `#L10-L20` range.
 */
export function CodeView({ code = "", lang = "text", hl = [], htmlLines, onLine }: {
  code?: string; lang?: Lang; hl?: number[]; htmlLines?: string[]; onLine?: (n: number, shift: boolean) => void;
}) {
  const lines = htmlLines ?? code.replace(/\n$/, "").split("\n");
  return (
    <div className="code">
      <table>
        <tbody>
          {lines.map((l, i) => (
            <tr key={i} id={`L${i + 1}`} className={hl.includes(i + 1) ? "hl" : ""}>
              <td className="ln" onClick={(e) => onLine?.(i + 1, e.shiftKey)}>{i + 1}</td>
              {htmlLines
                ? <td className="lc chroma" dangerouslySetInnerHTML={{ __html: l || " " }} />
                : <td className="lc">{l ? highlightLine(l, lang).map((t, j) => (t.cls ? <span key={j} className={t.cls}>{t.text}</span> : t.text)) : " "}</td>}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
