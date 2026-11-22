import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { CodeView } from "../components/CodeView";
import { toast } from "../components/toastBus";
import { useEffect, useState } from "react";
import { useShowAgents } from "../lib/agentFeatures";
import { mmss, useLeaseClock } from "../lib/leaseClock";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { GO_SRC } from "../mock/data";

const readHl = () => { const m = /^#L(\d+)(?:-L(\d+))?$/.exec(window.location.hash); if (!m) return [15]; const a = +m[1], z = +(m[2] ?? m[1]); return Array.from({ length: z - a + 1 }, (_, i) => a + i); };

/** File view (mockup `V.blob`): branch, path crumbs, Blame/Raw/Edit, last-commit header with size and language, highlighted source with `#L` anchors, and the path Lease hint*. */
export function RepoBlobMock({ owner, repo, path }: { owner: string; repo: string; path: string }) {
  const [agents] = useShowAgents();
  const left = useLeaseClock()[1];
  const [hl, setHl] = useState<number[]>(readHl);
  const [blame, setBlame] = useState(false);
  useEffect(() => { const on = () => setHl(readHl()); window.addEventListener("hashchange", on); return () => window.removeEventListener("hashchange", on); }, []);
  const segs = (path || "internal/retry/backoff.go").split("/");
  const b = `/${owner}/${repo}`;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" />
      <div className="row" style={{ marginBottom: 10 }}>
        <Button>main</Button>
        <span className="crumbs" style={{ margin: 0 }}><Link to={b}>{repo}</Link>{segs.slice(0, -1).map((s, i) => <span key={i}>/<Link to={`${b}/tree/${segs.slice(0, i + 1).join("/")}`}>{s}</Link></span>)}/<b>{segs.at(-1)}</b></span>
        <span style={{ flex: 1 }} />
        <Button sm variant={blame ? "pri" : "default"} onClick={() => setBlame(!blame)}>Blame</Button>
        <Button sm onClick={() => toast("Raw files are served from /raw/ (M5)")}>Raw</Button>
        <Button sm onClick={() => toast("Web editing arrives in M11")}>Edit</Button>
      </div>
      <Box plain title={<><Avatar who="james" sm /><b>James Walker</b><span className="hint">Introduce Backoff helper</span></>} right="26 lines, 612 B, Go">
        {blame ? (
          <div className="code"><table><tbody>{GO_SRC.split("\n").map((l, i) => (
            <tr key={i}><td className="ln" style={{ textAlign: "left", width: 170 }}>{i < 12 ? "e19b2c3 James Walker" : "5be2a94 scout"}</td><td className="ln">{i + 1}</td><td className="lc">{l || " "}</td></tr>
          ))}</tbody></table></div>
        ) : <CodeView code={GO_SRC} lang="go" hl={hl} />}
      </Box>
      <p className="hint" style={{ marginTop: 8 }}>Line {hl[0]} highlighted from <code>#L{hl[0]}</code>.{agents && <> Lease: <Chip tone="bronze">internal/retry/** leased by scout, {mmss(left).replace(/ \d+s$/, "")} left</Chip></>}</p>
    </div>
  );
}
