import { RunnersPanel } from "./RunnersPanel";
const WebhooksPanel = lazy(() => import("./WebhooksPanel").then((m) => ({ default: m.WebhooksPanel })));
import { CiEntriesPanel } from "./CiEntriesPanel";
import { lazy, Suspense, useRef, useState } from "react";
import { Avatar } from "../components/ui/Avatar";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { toast } from "../components/toastBus";
import { DangerZone } from "../components/ui/DangerZone";
import { FormRow } from "../components/ui/FormRow";
import { Input } from "../components/ui/Input";
import { SettingsLayout, type SettingsGroup } from "../components/ui/SettingsLayout";
import { Switch } from "../components/ui/Switch";
import { useShowAgents } from "../lib/agentFeatures";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { OrgInfo } from "../lib/orgs";
import { useApiGet } from "../lib/useApiGet";
import { OrgHeader } from "../parts/OrgHeader";
import { useUser } from "../lib/session";
import { useNavigate } from "../router/hooks";
import { AdminAudit } from "./AdminAudit";
import { AgentsPanel } from "./AgentsPanel";
import { NotFound } from "./NotFound";
import { OrgLabelsPanel } from "./OrgLabelsPanel";

const GROUPS: SettingsGroup[] = [
  { items: [{ id: "organization", label: "Organization" }, { id: "labels", label: "Labels" }, { id: "webhooks", label: "Webhooks" }] },
  { heading: "Pipelines", items: [{ id: "secrets", label: "Secrets" }, { id: "variables", label: "Variables" }, { id: "runners", label: "Runners" }] },
  { heading: "Security", items: [{ id: "audit-log", label: "Audit log" }] },
  { heading: "Agents", items: [{ id: "agents", label: "Agents", agentOnly: true }, { id: "policy", label: "Default Autonomy Policy", agentOnly: true }] },
];
const TITLES: Record<string, string> = { organization: "Organization", labels: "Labels", webhooks: "Webhooks", secrets: "Secrets", variables: "Variables", runners: "Runners", "audit-log": "Audit log", agents: "Agents", policy: "Default Autonomy Policy" };
const EMPTY: Record<string, [string, string]> = {
  policy: ["No Autonomy Policy yet", "The default policy for the Organization's Agents arrives with Agent policy support."],
};

/** `/{org}/-/settings/{section}`: Organization settings for owners on SettingsLayout. The Organization section holds profile, permissions, rename and delete (typed confirm); members and Teams live on their own tabs. Non-owners see 404. */
export function OrgSettings({ org, section = "organization" }: { org: string; section?: string }) {
  const navigate = useNavigate();
  const [agents] = useShowAgents();
  const user = useUser();
  const [avatarV, setAvatarV] = useState(0);
  const r = useApiGet<OrgInfo>(`/orgs/${org}?v=${avatarV}`);
  const [name, setName] = useState<string | null>(null);
  const [desc, setDesc] = useState<string | null>(null);
  const [web, setWeb] = useState<string | null>(null);
  const [loc, setLoc] = useState<string | null>(null);
  const file = useRef<HTMLInputElement>(null);
  const [newSlug, setNewSlug] = useState("");
  const [mc, setMc] = useState<boolean | null>(null);
  const [err, setErr] = useState("");
  if (r.loading) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (!r.data || !r.data.can_manage || !TITLES[section] || ((section === "policy" || section === "agents") && !agents)) return <NotFound />;
  const o = r.data.org;
  const run = async (fn: () => Promise<void>) => { setErr(""); try { await fn(); } catch (e) { setErr(errorText(e)); } };
  const empty = EMPTY[section];
  return (
    <div className="page">
      <OrgHeader info={r.data} tab="settings" />
      <SettingsLayout groups={GROUPS} base={`/${o.slug}/-/settings`} active={section} agents={agents} title={TITLES[section]!}>
        <FormError message={err} />
        {section === "organization" && <>
          <div>
            <FormRow label="Display name" htmlFor="os-name"><Input id="os-name" value={name ?? o.display_name} onChange={(e) => setName(e.target.value)} /></FormRow>
            <FormRow label="Description" htmlFor="os-desc"><Input id="os-desc" value={desc ?? o.description} onChange={(e) => setDesc(e.target.value)} /></FormRow>
            <FormRow label="Website" htmlFor="os-web"><Input id="os-web" value={web ?? o.website} onChange={(e) => setWeb(e.target.value)} placeholder="https://" /></FormRow>
            <FormRow label="Location" htmlFor="os-loc"><Input id="os-loc" value={loc ?? o.location} onChange={(e) => setLoc(e.target.value)} /></FormRow>
            <FormRow label="Avatar" help="PNG, JPEG or GIF, up to 512 KB.">
              <div className="row" style={{ gap: 8 }}>
                <Avatar name={o.display_name || o.slug} kind="org" size="lg" src={o.has_avatar ? `/api/v1/avatars/${o.slug}?v=${avatarV}` : undefined} />
                <input ref={file} type="file" accept="image/png,image/jpeg,image/gif" aria-label="Upload avatar" className="sr-only"
                  onChange={(e) => { const f = e.target.files?.[0]; if (f) void run(async () => { await api("PUT", `/orgs/${o.slug}/avatar`, f); setAvatarV(Date.now()); toast("Avatar updated"); }); e.target.value = ""; }} />
                <Button onClick={() => file.current?.click()}>Upload</Button>
                {o.has_avatar && <Button onClick={() => run(async () => { await api("DELETE", `/orgs/${o.slug}/avatar`); setAvatarV(Date.now()); toast("Avatar removed"); })}>Remove</Button>}
              </div>
            </FormRow>
            <FormRow label="Members can create Repositories" help="Otherwise only owners can."><Switch label="Members can create Repositories" checked={mc ?? o.member_create} onChange={(v) => run(async () => { await api("PATCH", `/orgs/${o.slug}`, { member_create: v }); setMc(v); toast("Saved"); })} /></FormRow>
            <Button variant="pri" onClick={() => run(async () => { await api("PATCH", `/orgs/${o.slug}`, { display_name: name ?? o.display_name, description: desc ?? o.description, website: web ?? o.website, location: loc ?? o.location }); toast("Saved"); })}>Save</Button>
          </div>
          <Box title="Rename"><div className="row" style={{ padding: 14, gap: 8 }}>
            <Input aria-label="New name" value={newSlug} onChange={(e) => setNewSlug(e.target.value.toLowerCase())} placeholder={o.slug} />
            <Button disabled={!newSlug} onClick={() => run(async () => { await api("POST", `/orgs/${o.slug}/rename`, { slug: newSlug }); toast(`Renamed to ${newSlug}`); navigate(`/${newSlug}/-/settings/organization`); })}>Rename</Button>
          </div><p className="hint" style={{ padding: "0 14px 14px" }}>The old name keeps redirecting for 90 days.</p></Box>
          <DangerZone actions={[{ id: "delete", title: "Delete this Organization", help: "Deletes its Repositories and Teams. This cannot be undone.", button: "Delete", confirmName: o.slug,
            onConfirm: () => void run(async () => { await api("DELETE", `/orgs/${o.slug}`); navigate("/"); }) }]} />
        </>}
        {section === "agents" && <AgentsPanel org={o.slug} me={user?.username ?? ""} />}
        {section === "audit-log" && <AdminAudit path={`/orgs/${o.slug}/audit-log`} />}
        {section === "labels" && <Box title="Organization labels"><OrgLabelsPanel org={o.slug} /></Box>}
        {(section === "secrets" || section === "variables") && <Box title={TITLES[section]!}><CiEntriesPanel base={`/orgs/${o.slug}`} kind={section} /></Box>}
        {section === "runners" && <Box title="Runners"><RunnersPanel base={`/orgs/${o.slug}`} /></Box>}
        {section === "webhooks" && <Box title="Webhooks"><Suspense fallback={null}><WebhooksPanel base={`/orgs/${o.slug}`} /></Suspense></Box>}
        {empty && <Box title={TITLES[section]!}><EmptyState title={empty[0]} hint={empty[1]} /></Box>}
      </SettingsLayout>
    </div>
  );
}
