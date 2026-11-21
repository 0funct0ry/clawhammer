import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { Markdown } from "../components/Markdown";
import { toast } from "../components/toastBus";
import { useShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "../parts/RepoHead";

const ASSETS: [string, string, number][] = [["atlas-api_0.9.0_linux_amd64.tar.gz", "8.1 MB", 214], ["atlas-api_0.9.0_linux_arm64.tar.gz", "7.6 MB", 61], ["checksums.txt", "312 B", 88], ["Source code (zip)", "", 0], ["Source code (tar.gz)", "", 0]];

/** Releases (mockup `V.releases`): latest Release with grouped notes (Agents credited with their Sponsor) and the asset list with download counts. */
export function Releases({ owner, repo }: { owner: string; repo: string }) {
  const [agents] = useShowAgents();
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="releases" />
      <Box title={<><span style={{ fontSize: 16 }}>v0.9.0</span><Chip tone="ok">Latest</Chip></>} right="tag v0.9.0, published 3 days ago by Daniel Brooks">
        <Markdown style={{ fontSize: 13.5 }}>
          <h3 style={{ marginTop: 0 }}>Features</h3>
          <ul><li>Idempotency keys for POST endpoints (#48, by <b>scout</b>{agents ? ", agent sponsored by Daniel Brooks" : ""})</li><li>Worker pool size flag (#45, Emily Carter)</li></ul>
          <h3>Fixes</h3><ul><li>Close idle connections before drain (#54, Tom Reed)</li></ul>
        </Markdown>
        <div className="list" style={{ borderTop: "1px solid var(--line)" }}>
          {ASSETS.map(([n, s, d]) => <div key={n} className="hov" role="button" tabIndex={0} onClick={() => toast(`Downloading ${n}`)}>📦 <span>{n}</span><span className="end">{s}{d ? `, ${d} downloads` : ""}</span></div>)}
        </div>
      </Box>
    </div>
  );
}
