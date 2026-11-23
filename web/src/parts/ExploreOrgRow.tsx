import { Avatar } from "../components/ui/Avatar";
import type { ExploreOrg } from "../lib/shell";
import { Link } from "../router/Link";

/** One Explore row for an Organization: avatar, name, description and "@slug · N repositories · N members". */
export function ExploreOrgRow({ org }: { org: ExploreOrg }) {
  return (
    <li className="flex items-center gap-3 border-b border-border-subtle px-4 py-3 last:border-0">
      <Avatar name={org.display_name || org.slug} kind="org" size="lg" />
      <div className="min-w-0">
        <Link to={`/${org.slug}`}><b>{org.display_name || org.slug}</b></Link>
        {org.description && <div className="truncate text-muted-foreground">{org.description}</div>}
        <div className="text-xs text-muted-foreground">@{org.slug} · {org.repo_count} repositories · {org.member_count} members</div>
      </div>
    </li>
  );
}
