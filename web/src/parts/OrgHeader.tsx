import { Avatar } from "../components/ui/Avatar";
import { useShowAgents } from "../lib/agentFeatures";
import type { OrgInfo } from "../lib/orgs";
import { Link } from "../router/Link";

export type OrgTab = "repositories" | "members" | "teams" | "agents" | "settings";

/**
 * Organization header band: avatar, display name, description and the tab bar (Repositories, Members and Teams for members,
 * Agents when agent features are on, Settings for owners). Props: `info` (GET /orgs/{slug}) and `tab` (the active one, marked aria-current).
 */
export function OrgHeader({ info, tab }: { info: OrgInfo; tab: OrgTab }) {
  const [agents] = useShowAgents();
  const o = info.org;
  const b = `/${o.slug}`;
  const tabs: [OrgTab, string, string][] = [["repositories", "Repositories", b]];
  if (info.role) tabs.push(["members", "Members", `${b}/-/members`], ["teams", "Teams", `${b}/-/teams`]);
  if (agents) tabs.push(["agents", "Agents", `${b}/-/agents`]);
  if (info.can_manage) tabs.push(["settings", "Settings", `${b}/-/settings/organization`]);
  return (
    <header className="mb-4 border-b border-border">
      <div className="flex items-center gap-3 pb-3">
        <Avatar name={o.display_name || o.slug} kind="org" size="lg" />
        <div><h1 className="h1">{o.display_name || o.slug}</h1><p className="sub">Organization{o.description ? `, ${o.description}` : ""}</p></div>
      </div>
      <nav aria-label="Organization" className="flex gap-1">
        {tabs.map(([id, label, to]) => (
          <Link key={id} to={to} aria-current={tab === id ? "page" : undefined}
            className={`border-b-2 px-3 py-2 text-[13px] ${tab === id ? "border-primary font-medium" : "border-transparent text-muted-foreground hover:text-foreground"}`}>{label}</Link>
        ))}
      </nav>
    </header>
  );
}
