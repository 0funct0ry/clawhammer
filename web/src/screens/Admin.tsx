import { lazy, Suspense } from "react";
import { Box } from "../components/Box";
import { EmptyState } from "../components/EmptyState";
import { SettingsLayout, type SettingsGroup } from "../components/ui/SettingsLayout";
import { useShowAgents } from "../lib/agentFeatures";
import { useNavigate } from "../router/hooks";
import { AdminAudit } from "./AdminAudit";
import { AdminConfig } from "./AdminConfig";
import { AdminDashboard } from "./AdminDashboard";
import { AdminInvites } from "./AdminInvites";
import { AdminOrgs } from "./AdminOrgs";
import { AdminRepos } from "./AdminRepos";
import { AdminTasks } from "./AdminTasks";
import { AdminUsers } from "./AdminUsers";
import { RunnersPanel } from "./RunnersPanel";
import { NotFound } from "./NotFound";
const AdminSettings = lazy(() => import("./AdminSettings").then((m) => ({ default: m.AdminSettings })));
const AdminStorage = lazy(() => import("./AdminStorage").then((m) => ({ default: m.AdminStorage })));
const AdminMirrors = lazy(() => import("./AdminMirrors").then((m) => ({ default: m.AdminMirrors })));

const GROUPS: SettingsGroup[] = [
  { heading: "Maintenance", items: [{ id: "dashboard", label: "Dashboard" }, { id: "tasks", label: "Tasks and queues" }] },
  { heading: "Identity and access", items: [{ id: "users", label: "Users" }, { id: "invites", label: "Invites" }, { id: "organizations", label: "Organizations" }] },
  { heading: "Code assets", items: [{ id: "repositories", label: "Repositories" }, { id: "storage", label: "Storage" }] },
  { heading: "Pipelines", items: [{ id: "runners", label: "Runners" }, { id: "mirrors", label: "Mirrors" }] },
  { heading: "Configuration", items: [{ id: "site-settings", label: "Site settings" }, { id: "configuration", label: "Configuration" }, { id: "audit-log", label: "Audit log" }] },
  { heading: "Agents", items: [{ id: "agent-policy", label: "Instance agent policy", agentOnly: true }] },
];
const TITLES: Record<string, string> = { dashboard: "Dashboard", tasks: "Tasks and queues", users: "Users", invites: "Invites", organizations: "Organizations", repositories: "Repositories", storage: "Storage", runners: "Runners", mirrors: "Mirrors", "site-settings": "Site settings", configuration: "Configuration", "audit-log": "Audit log", "agent-policy": "Instance agent policy" };
const LEGACY: Record<string, string> = { overview: "dashboard", settings: "configuration" };
const EMPTY: Record<string, [string, string]> = {
  "agent-policy": ["No instance Autonomy Policy yet", "The instance-wide default policy for Agents arrives with Agent policy support."],
};

/** Site administration on SettingsLayout with the grouped left menu (`/admin/{section}`). Every section shows real data or an honest empty state; old ids (overview, settings) redirect. */
export function Admin({ section = "dashboard" }: { section?: string }) {
  const [agents] = useShowAgents();
  const navigate = useNavigate();
  if (LEGACY[section]) { navigate(`/admin/${LEGACY[section]}`, { replace: true }); return null; }
  if (!TITLES[section] || (section === "agent-policy" && !agents)) return <NotFound agentOff={section === "agent-policy"} />;
  const empty = EMPTY[section];
  return (
    <div className="page">
      <h1 className="h1 mb-4">Site administration</h1>
      <SettingsLayout groups={GROUPS} base="/admin" active={section} agents={agents} title={TITLES[section]!}>
        {section === "dashboard" && <AdminDashboard />}
        {section === "tasks" && <AdminTasks />}
        {section === "users" && <AdminUsers />}
        {section === "invites" && <AdminInvites />}
        {section === "organizations" && <AdminOrgs />}
        {section === "repositories" && <AdminRepos />}
        {section === "storage" && <Suspense fallback={null}><AdminStorage /></Suspense>}
        {section === "site-settings" && <Suspense fallback={null}><AdminSettings /></Suspense>}
        {section === "configuration" && <AdminConfig />}
        {section === "audit-log" && <AdminAudit />}
        {section === "mirrors" && <Suspense fallback={null}><AdminMirrors /></Suspense>}
        {section === "runners" && <Box title="Runners"><RunnersPanel base="" /></Box>}
        {empty && <Box title={TITLES[section]!}><EmptyState title={empty[0]} hint={empty[1]} /></Box>}
      </SettingsLayout>
    </div>
  );
}
