import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { CopyField } from "../components/CopyField";
import type { RepoResponse } from "../lib/repos";
import { Link } from "../router/Link";
import { EmptyRepo } from "./EmptyRepo";

/**
 * A real Repository's home (M3): name, visibility and description from GET /repos/{owner}/{name},
 * and for an empty Repository the HTTP quick-setup. Browsing the code arrives in M5, so a
 * non-empty Repository shows its clone URL and last push for now.
 */
export function RepoHome({ data }: { data: RepoResponse }) {
  const { repo, clone } = data;
  return (
    <div className="page">
      <div className="crumbs"><Link to={`/${repo.owner}`}>{repo.owner}</Link>/<b>{repo.name}</b><Chip>{repo.visibility}</Chip></div>
      {repo.description && <p className="sub">{repo.description}</p>}
      {repo.empty ? <EmptyRepo url={clone.http} branch={repo.default_branch} /> : (
        <Box title="Clone">
          <div style={{ padding: 14, display: "grid", gap: 8 }}>
            <CopyField label="HTTP clone URL" value={clone.http} />
            <p className="hint">Default branch <code>{repo.default_branch}</code>, last push {repo.pushed_at ? new Date(repo.pushed_at).toLocaleString() : "never"}. The code browser arrives in a later milestone.</p>
          </div>
        </Box>
      )}
    </div>
  );
}
