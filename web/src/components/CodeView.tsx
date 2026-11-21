import { highlightLine, type Lang } from "../lib/highlight";

/**
 * Mockup `.code` table: line numbers, `id="L<n>"` anchors, token colours for
 * Go/YAML/TOML, and `hl` lines tinted straw (from `#L15` links).
 */
export function CodeView({ code, lang = "text", hl = [] }: { code: string; lang?: Lang; hl?: number[] }) {
  const lines = code.replace(/\n$/, "").split("\n");
  return (
    <div className="code">
      <table>
        <tbody>
          {lines.map((l, i) => (
            <tr key={i} id={`L${i + 1}`} className={hl.includes(i + 1) ? "hl" : ""}>
              <td className="ln">{i + 1}</td>
              <td className="lc">{l ? highlightLine(l, lang).map((t, j) => (t.cls ? <span key={j} className={t.cls}>{t.text}</span> : t.text)) : " "}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
