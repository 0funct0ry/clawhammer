import { useShowAgents } from "../lib/agentFeatures";
import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { VerifiedBadge } from "../components/VerifiedBadge";
import { ago, short, type CommitDoc } from "../lib/browse";
import { CommitStatusIcon } from "../components/pipeline/CommitStatusIcon";
import { Link } from "../router/Link";

/** Commits tab of a Pull Request: the commits in the range, newest first, each linking to its commit page; a commit with a Generated-by trailer shows a violet agent badge when agent features are on. */
export function PullCommits({ owner, repo, commits }: { owner: string; repo: string; commits: CommitDoc[] }) {
  const [agents] = useShowAgents();
  return (
    <Box><div className="list">
      {commits.map((c) => (
        <Link key={c.sha} to={`/${owner}/${repo}/commit/${c.sha}`} data-row="">
          <Avatar who={c.author.name} sm />
          <div style={{ minWidth: 0 }}><div className="t">{c.subject}</div><div className="m">{c.author.name} committed {ago(c.author.when)}{agents && c.generated_by && <> <span className="agentchip" title={`Generated-by: ${c.generated_by}`}>agent</span></>}</div></div>
          <span className="end"><CommitStatusIcon state={c.status} to={`/${owner}/${repo}/commit/${c.sha}`} /> <VerifiedBadge state={c.verification} /> <code>{short(c.sha)}</code></span>
        </Link>
      ))}
      {commits.length === 0 && <div className="empty">No commits.</div>}
    </div></Box>
  );
}
