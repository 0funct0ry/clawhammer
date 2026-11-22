import { Chip } from "../components/Chip";
import type { Repo } from "../lib/repos";
import { Link } from "../router/Link";

/** One row of a Repository list: name (linked), visibility chip, description and last push. */
export function RepoRow({ repo }: { repo: Repo }) {
  return (
    <Link to={`/${repo.owner}/${repo.name}`} data-row="">
      <div style={{ minWidth: 0 }}>
        <div className="t">{repo.name} <Chip>{repo.visibility}</Chip></div>
        {repo.description && <div className="m">{repo.description}</div>}
      </div>
      <span className="end">{repo.pushed_at ? `pushed ${new Date(repo.pushed_at).toLocaleDateString()}` : "empty"}</span>
    </Link>
  );
}
