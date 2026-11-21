import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { useShowAgents } from "../lib/agentFeatures";

const ROWS: [string, string][] = [["c41d9a0", "Fix Backoff attempt count; treat 0 as one attempt"], ["8b2e771", "Add failing table test for Backoff attempts"]];

/** PR Commits tab (mockup): agent commits with Generated-by and Co-authored-by trailers. */
export function PrCommits() {
  const [agents] = useShowAgents();
  return (
    <Box><div className="list">
      {ROWS.map(([s, m]) => (
        <div key={s}><Avatar who="scout" sm /><div><div className="t">{m}</div><div className="m">{agents ? "Generated-by: scout (anthropic/claude-opus-5-5), " : ""}Co-authored-by: Daniel Brooks</div></div>
          <span className="end">{agents && <Chip tone="violet">agent</Chip>}<code>{s}</code></span></div>
      ))}
    </div></Box>
  );
}
