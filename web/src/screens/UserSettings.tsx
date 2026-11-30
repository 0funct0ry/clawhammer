import { lazy, Suspense } from "react";
import { Box } from "../components/Box";
import { EmptyState } from "../components/EmptyState";
import { SettingsLayout, type SettingsGroup } from "../components/ui/SettingsLayout";
import { useShowAgents } from "../lib/agentFeatures";
import { useUser } from "../lib/session";
import { useNavigate } from "../router/hooks";
import { RunnersPanel } from "./RunnersPanel";
import { CiEntriesPanel } from "./CiEntriesPanel";
import { NotFound } from "./NotFound";
import { ProfileForm } from "./ProfileForm";
import { SettingsAccount } from "./SettingsAccount";
import { SettingsAppearance } from "./SettingsAppearance";
import { SettingsKeys } from "./SettingsKeys";
const SettingsNotifications = lazy(() => import("./SettingsNotifications").then((m) => ({ default: m.SettingsNotifications })));
import { SettingsOrgs } from "./SettingsOrgs";
import { SettingsSecurity } from "./SettingsSecurity";
import { TokensPanel } from "./TokensPanel";

const GROUPS: SettingsGroup[] = [
  { heading: "Account", items: [{ id: "profile", label: "Public profile" }, { id: "account", label: "Account" }, { id: "appearance", label: "Appearance" }, { id: "notifications", label: "Notifications" }] },
  { heading: "Access", items: [{ id: "security", label: "Password and 2FA" }, { id: "keys", label: "SSH and GPG keys" }, { id: "tokens", label: "Access tokens" }] },
  { heading: "Pipelines", items: [{ id: "secrets", label: "Secrets" }, { id: "variables", label: "Variables" }, { id: "runners", label: "Runners" }] },
  { heading: "Memberships", items: [{ id: "organizations", label: "Organizations" }, { id: "agents", label: "Sponsored Agents", agentOnly: true }] },
];
const TITLES: Record<string, string> = { profile: "Public profile", account: "Account", appearance: "Appearance", notifications: "Notifications", security: "Password and 2FA", keys: "SSH and GPG keys", tokens: "Access tokens", secrets: "Secrets", variables: "Variables", runners: "Runners", organizations: "Organizations", agents: "Sponsored Agents" };
const LEGACY: Record<string, string> = { password: "security", gpg: "keys" };

/** User settings on SettingsLayout (`/settings/{section}`). Old ids (password, gpg) redirect to Password and 2FA and SSH and GPG keys. */
export function UserSettings({ section = "profile" }: { section?: string }) {
  const user = useUser();
  const [agents] = useShowAgents();
  const navigate = useNavigate();
  if (!user) return null;
  if (LEGACY[section]) { navigate(`/settings/${LEGACY[section]}`, { replace: true }); return null; }
  if (!TITLES[section] || (section === "agents" && !agents)) return <NotFound agentOff={section === "agents"} />;
  return (
    <div className="page">
      <h1 className="h1">Settings</h1>
      <p className="sub mb-4">Signed in as @{user.username}</p>
      <SettingsLayout groups={GROUPS} base="/settings" active={section} agents={agents} title={TITLES[section]!}>
        {section === "profile" && <ProfileForm key={user.id} user={user} />}
        {section === "account" && <SettingsAccount user={user} />}
        {section === "appearance" && <SettingsAppearance user={user} />}
        {section === "notifications" && <Suspense fallback={null}><SettingsNotifications /></Suspense>}
        {section === "security" && <SettingsSecurity />}
        {section === "keys" && <SettingsKeys />}
        {section === "tokens" && <Box title="Personal Access Tokens"><TokensPanel /></Box>}
        {(section === "secrets" || section === "variables") && <Box title={TITLES[section]!}><CiEntriesPanel base="/user" kind={section} /></Box>}
        {section === "runners" && <Box title="Runners"><RunnersPanel base="/user" /></Box>}
        {section === "organizations" && <SettingsOrgs />}
        {section === "agents" && <Box title="Sponsored Agents"><EmptyState title="No sponsored Agents yet" hint="Agents you sponsor will be listed here." /></Box>}
      </SettingsLayout>
    </div>
  );
}
