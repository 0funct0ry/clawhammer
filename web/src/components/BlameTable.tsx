import { useShowAgents } from "../lib/agentFeatures";
import type { BlameGroup } from "../lib/browse";
import { ago, short } from "../lib/browse";
import { Link } from "../router/Link";

/** Age heat: 0 (oldest) .. 1 (newest) mapped to a blue strip opacity. */
function heat(when: string, min: number, max: number) {
  const t = new Date(when).getTime();
  return max === min ? 1 : (t - min) / (max - min);
}

/**
 * Blame view: lines grouped by the commit that introduced them, each group showing SHA, author, age
 * and subject (plus a violet agent badge when the commit has a Generated-by trailer and agent features are on), with a heat strip (newer = stronger) and highlighted source. Groups link to their commit.
 */
export function BlameTable({ groups, base }: { groups: BlameGroup[]; base: string }) {
  const [agents] = useShowAgents();
  const times = groups.map((g) => new Date(g.when).getTime());
  const min = Math.min(...times), max = Math.max(...times);
  return (
    <div className="code">
      <table>
        <tbody>
          {groups.flatMap((g) => g.lines.map((l, i) => (
            <tr key={`${g.sha}-${g.start + i}`} id={`L${g.start + i}`}>
              <td className="ln" style={{ textAlign: "left", width: 260, borderLeft: `4px solid color-mix(in srgb, var(--primary) ${Math.round(15 + 85 * heat(g.when, min, max))}%, transparent)`, whiteSpace: "nowrap", overflow: "hidden" }}>
                {i === 0 && <><Link to={`${base}/commit/${g.sha}`}><code>{short(g.sha)}</code></Link> <span title={g.subject}>{g.author}</span>{agents && g.generated_by && <> <span className="agentchip" title={`Generated-by: ${g.generated_by}`}>agent</span></>} <span className="hint">{ago(g.when)}</span></>}
              </td>
              <td className="ln">{g.start + i}</td>
              <td className="lc chroma" dangerouslySetInnerHTML={{ __html: l || " " }} />
            </tr>
          )))}
        </tbody>
      </table>
    </div>
  );
}
