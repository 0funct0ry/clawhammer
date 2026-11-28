import { Icon, type IconName } from "../icons/Icon";
import { useShowAgents } from "../lib/agentFeatures";
import { usePath } from "../router/hooks";
import { Link } from "../router/Link";

const LINKS: { to: string; label: string; icon: IconName; agent?: boolean }[] = [
  { to: "/issues", label: "Issues", icon: "issue" }, { to: "/pulls", label: "Pull Requests", icon: "pr" }, { to: "/milestones", label: "Milestones", icon: "milestone" },
  { to: "/explore/repos", label: "Explore", icon: "explore" }, { to: "/agents", label: "Agents", icon: "bot", agent: true },
];

/** Top-bar navigation links (Issues, Pull Requests, Milestones, Explore, Agents*). Hidden below 1000 px, where the ⌘K palette carries the same destinations. The current section gets aria-current. */
export function NavLinks() {
  const path = usePath();
  const [agents] = useShowAgents();
  const on = (to: string) => path === to || path.startsWith(`/${to.split("/")[1]}/`);
  return (
    <nav className="tnav" aria-label="Primary">
      {LINKS.filter((l) => !l.agent || agents).map((l) => (
        <Link key={l.to} to={l.to} className={`${on(l.to) ? "on" : ""}${l.agent ? " agent" : ""}`.trim() || undefined} aria-current={on(l.to) ? "page" : undefined}><Icon name={l.icon} size={14} />{l.label}</Link>
      ))}
    </nav>
  );
}
