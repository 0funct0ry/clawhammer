import { StatusIcon } from "../components/StatusIcon";
import { Icon, type IconName } from "../icons/Icon";
import { useShowAgents } from "../lib/agentFeatures";
import { railKey } from "../lib/routeKey";
import { usePath } from "../router/hooks";
import { Link } from "../router/Link";
import { REPOS, TEAMS, ORG, repoBase } from "../mock/data";
import { runStore } from "../lib/runStream";

const NAV: [to: string, label: string, key: IconName, n?: string, agent?: boolean][] = [
  ["/", "Home", "home"], [repoBase, "Repositories", "repo"], [`${repoBase}/issues`, "Issues", "issues", "14"],
  [`${repoBase}/pulls`, "Pull Requests", "pulls", "6"], [`${repoBase}/runs`, "Runs", "runs", "live"],
  ["/agents", "Agents", "agents", "3", true], [`${repoBase}/leases`, "Leases", "leases", "4", true],
  [`${repoBase}/releases`, "Releases", "releases"], ["/admin", "Admin", "admin"],
];

/**
 * Mockup left rail: primary nav with counts and a pulsing "live" dot while a Run
 * is in progress, then Repositories (with status), Teams and the instance footer.
 * Agents and Leases are absent when agent features are off.
 */
export function Rail() {
  const active = railKey(usePath());
  const [agents] = useShowAgents();
  const run = runStore.use();
  return (
    <nav className="rail" aria-label="Primary">
      {NAV.filter(([, , , , ag]) => !ag || agents).map(([to, label, key, n]) => (
        <Link key={key} to={to} className={`nav${active === key ? " on" : ""}`} aria-current={active === key ? "page" : undefined}>
          <Icon name={key} />{label}
          {n === "live" ? (!run.done && <span className="live" title="1 Run in progress" />) : n && <span className="n">{n}</span>}
        </Link>
      ))}
      <h6>Repositories</h6>
      {REPOS.slice(0, 4).map((r) => (
        <Link key={r.n} to={`/${ORG}/${r.n}`} className="nav"><StatusIcon s={r.st === "run" && run.done ? "err" : r.st} />{r.n}</Link>
      ))}
      <h6>Teams</h6>
      {TEAMS.map((t) => <Link key={t} to={`/${ORG}`} className="nav">{t}</Link>)}
      <div className="foot">v1.0.0, SQLite, embedded Runner {run.done ? "idle (0/1)" : "busy (1/1)"}</div>
    </nav>
  );
}
