import { Avatar } from "../components/ui/Avatar";
import type { ExploreUser } from "../lib/shell";
import { Link } from "../router/Link";

/** One Explore row for a user: avatar, display name, `@username · joined <year>`. */
export function ExploreUserRow({ user }: { user: ExploreUser }) {
  return (
    <li className="flex items-center gap-3 border-b border-border-subtle px-4 py-3 last:border-0">
      <Avatar name={user.display_name || user.username} size="lg" />
      <div><Link to={`/${user.username}`}><b>{user.display_name || user.username}</b></Link><div className="text-xs text-muted-foreground">@{user.username} · joined {new Date(user.created_at).getFullYear()}</div></div>
    </li>
  );
}
