import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { Who } from "../components/Who";
import { useShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { COMMITS, person } from "../mock/data";

/** History of main (mockup `V.commits`): lane graph dots (violet for agent commits), message, author line with Generated-by note, Verified chip and SHA. */
export function RepoCommitsMock({ owner, repo }: { owner: string; repo: string }) {
  const [agents] = useShowAgents();
  const navigate = useNavigate();
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" />
      <h2 className="h1" style={{ fontSize: 16, marginBottom: 12 }}>History of main</h2>
      <Box><table className="t commitg"><tbody>
        {COMMITS.map(([s, m, a, t, v, ag]) => (
          <tr key={s} data-row="" style={{ cursor: "pointer" }} onClick={() => navigate(`/${owner}/${repo}/commit/${s}`)}>
            <td><svg width="20" height="30" aria-hidden="true"><path d="M10 0v30" stroke="var(--line)" strokeWidth="2" /><circle cx="10" cy="15" r="4.5" fill="var(--panel)" stroke={ag && agents ? "var(--violet)" : "var(--blue)"} strokeWidth="2" /></svg></td>
            <td><div className="t" style={{ fontWeight: 550 }}>{m}</div><div className="hint">{ag && agents ? <><Who k={a} /> via Generated-by trailer, sponsored by Daniel Brooks</> : person(a)?.name} committed {t}</div></td>
            <td style={{ textAlign: "right" }}>{v ? <Chip tone="ok">Verified</Chip> : <Chip>Unverified</Chip>}</td>
            <td style={{ width: 90 }}><code>{s}</code></td>
          </tr>
        ))}
      </tbody></table></Box>
    </div>
  );
}
