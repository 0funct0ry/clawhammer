import { useShowAgents } from "../lib/agentFeatures";
import { usePath } from "../router/hooks";
import { Link } from "../router/Link";

const LINKS: { to: string; label: string; agent?: boolean }[] = [
  { to: "/issues", label: "Issues" }, { to: "/pulls", label: "Pull Requests" }, { to: "/milestones", label: "Milestones" },
  { to: "/explore/repos", label: "Explore" }, { to: "/agents", label: "Agents", agent: true },
];

/** Top-bar navigation links (Issues, Pull Requests, Milestones, Explore, Agents*). Hidden below 1000 px, where the ⌘K palette carries the same destinations. The current section gets aria-current. */
export function NavLinks() {
  const path = usePath();
  const [agents] = useShowAgents();
  const on = (to: string) => path === to || path.startsWith(`/${to.split("/")[1]}/`);
  return (
    <nav className="tnav" aria-label="Primary">
      {LINKS.filter((l) => !l.agent || agents).map((l) => (
        <Link key={l.to} to={l.to} className={on(l.to) ? "on" : undefined} aria-current={on(l.to) ? "page" : undefined}>{l.label}</Link>
      ))}
    </nav>
  );
}
