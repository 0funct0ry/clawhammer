import { Icon, type IconName } from "../icons/Icon";
import { Avatar } from "../components/ui/Avatar";
import { useShowAgents } from "../lib/agentFeatures";
import type { OrgInfo } from "../lib/orgs";
import { HeaderBand } from "../components/layout/HeaderBand";
import { useNavigate } from "../router/hooks";

export type OrgTab = "repositories" | "members" | "teams" | "agents" | "settings";

/**
 * Organization header band: avatar, display name, description and the tab bar (Repositories, Members and Teams for members,
 * Agents when agent features are on, Settings for owners). Props: `info` (GET /orgs/{slug}) and `tab` (the active one, marked aria-current).
 */
export function OrgHeader({ info, tab }: { info: OrgInfo; tab: OrgTab }) {
  const [agents] = useShowAgents();
  const o = info.org;
  const b = `/${o.slug}`;
  const tabs: [OrgTab, string, string, IconName][] = [["repositories", "Repositories", b, "repo"]];
  if (info.role) tabs.push(["members", "Members", `${b}/-/members`, "users"], ["teams", "Teams", `${b}/-/teams`, "users"]);
  if (agents) tabs.push(["agents", "Agents", `${b}/-/agents`, "bot"]);
  if (info.can_manage) tabs.push(["settings", "Settings", `${b}/-/settings/organization`, "settings"]);
  const nav = useNavigate();
  return (
    <HeaderBand bleed
      leading={<Avatar name={o.display_name || o.slug} kind="org" size="lg" src={o.has_avatar ? `/api/v1/avatars/${o.slug}` : undefined} />}
      title={<><b>{o.display_name || o.slug}</b> <span className="text-sm font-medium text-muted-foreground">@{o.slug}</span></>}
      description={<span className="flex flex-wrap items-center gap-x-3 gap-y-1 text-[13px]">
        {o.description && <span>{o.description}</span>}
        {o.website && <a href={o.website} rel="nofollow noopener noreferrer" className="inline-flex items-center gap-1 text-muted-foreground"><Icon name="globe" size={14} />{o.website.replace(/^https?:\/\//, "")}</a>}
        {o.location && <span className="inline-flex items-center gap-1"><Icon name="map" size={14} />{o.location}</span>}
      </span>}
      tabs={tabs.map(([id, label, , icon]) => ({ id, label, icon }))} tab={tab} onTab={(id) => nav(tabs.find((t) => t[0] === id)?.[2] ?? b)} tabsLabel="Organization"
    />
  );
}
