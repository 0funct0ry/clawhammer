import { Badge } from "../components/ui/Badge";
import { Icon } from "../icons/Icon";
import { ago } from "../lib/browse";
import type { Repo } from "../lib/repos";
import { Link } from "../router/Link";

/** One Explore card for a Repository: `owner/name`, visibility badge, description and "Updated …". */
export function ExploreRepoRow({ repo }: { repo: Repo }) {
  return (
    <li className="grid gap-1 border-b border-border-subtle px-4 py-3 last:border-0">
      <div className="flex items-center gap-2"><Icon name="repo" size={15} /><Link to={`/${repo.owner}/${repo.name}`}><b>{repo.owner}/{repo.name}</b></Link><Badge variant="outline">{repo.visibility}</Badge></div>
      {repo.description && <div className="text-muted-foreground">{repo.description}</div>}
      <div className="text-xs text-subtle">Updated {ago(repo.pushed_at ?? repo.created_at)}</div>
    </li>
  );
}
