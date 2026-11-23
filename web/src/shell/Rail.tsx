import { Icon, type IconName } from "../icons/Icon";
import { useShowAgents } from "../lib/agentFeatures";
import { railKey } from "../lib/routeKey";
import { useUser } from "../lib/session";
import { usePath } from "../router/hooks";
import { Link } from "../router/Link";

const NAV: [to: string, label: string, key: IconName, agent?: boolean][] = [
  ["/", "Home", "home"], ["/issues", "Issues", "issues"], ["/pulls", "Pull Requests", "pulls"], ["/agents", "Agents", "agents", true],
];

/**
 * Left rail (replaced by the top bar in M10.3): global Home, Issues and Pull Requests lists,
 * Agents* when agent features are on, and Admin for site administrators. No counts and no
 * Repository list until the M10.3 shell provides real ones.
 */
export function Rail() {
  const active = railKey(usePath());
  const [agents] = useShowAgents();
  const user = useUser();
  const nav = NAV.filter(([, , , ag]) => !ag || agents);
  if (user?.is_site_admin) nav.push(["/admin", "Admin", "admin"]);
  return (
    <nav className="rail" aria-label="Primary">
      {nav.map(([to, label, key]) => (
        <Link key={key} to={to} className={`nav${active === key ? " on" : ""}`} aria-current={active === key ? "page" : undefined}>
          <Icon name={key} />{label}
        </Link>
      ))}
    </nav>
  );
}
