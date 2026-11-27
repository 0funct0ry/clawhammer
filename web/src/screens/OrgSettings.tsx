import { useState } from "react";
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
import { useNavigate } from "../router/hooks";
import { NotFound } from "./NotFound";
import { OrgLabelsPanel } from "./OrgLabelsPanel";

const GROUPS: SettingsGroup[] = [
  { items: [{ id: "organization", label: "Organization" }, { id: "labels", label: "Labels" }, { id: "webhooks", label: "Webhooks" }] },
  { heading: "Pipelines", items: [{ id: "secrets", label: "Secrets" }, { id: "runners", label: "Runners" }] },
  { heading: "Security", items: [{ id: "audit-log", label: "Audit log" }] },
  { heading: "Agents", items: [{ id: "policy", label: "Default Autonomy Policy", agentOnly: true }] },
];
const TITLES: Record<string, string> = { organization: "Organization", labels: "Labels", webhooks: "Webhooks", secrets: "Secrets", runners: "Runners", "audit-log": "Audit log", policy: "Default Autonomy Policy" };
const EMPTY: Record<string, [string, string]> = {
  webhooks: ["No Webhooks yet", "Organization Webhooks fire for every Repository once Webhooks are available."],
  secrets: ["No Secrets yet", "Organization Secrets are shared with Pipelines once they are available."],
  runners: ["No Runners yet", "Runners appear here once Pipelines are available."],
  "audit-log": ["No audit entries yet", "Organization events will be listed here."],
  policy: ["No Autonomy Policy yet", "The default policy for the Organization's Agents arrives with Agent policy support."],
};

/** `/{org}/-/settings/{section}`: Organization settings for owners on SettingsLayout. The Organization section holds profile, permissions, rename and delete (typed confirm); members and Teams live on their own tabs. Non-owners see 404. */
export function OrgSettings({ org, section = "organization" }: { org: string; section?: string }) {
  const navigate = useNavigate();
  const [agents] = useShowAgents();
  const r = useApiGet<OrgInfo>(`/orgs/${org}`);
  const [name, setName] = useState<string | null>(null);
  const [desc, setDesc] = useState<string | null>(null);
  const [newSlug, setNewSlug] = useState("");
  const [mc, setMc] = useState<boolean | null>(null);
  const [err, setErr] = useState("");
  if (r.loading) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (!r.data || !r.data.can_manage || !TITLES[section] || (section === "policy" && !agents)) return <NotFound />;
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
            <FormRow label="Members can create Repositories" help="Otherwise only owners can."><Switch label="Members can create Repositories" checked={mc ?? o.member_create} onChange={(v) => run(async () => { await api("PATCH", `/orgs/${o.slug}`, { member_create: v }); setMc(v); toast("Saved"); })} /></FormRow>
            <Button variant="pri" onClick={() => run(async () => { await api("PATCH", `/orgs/${o.slug}`, { display_name: name ?? o.display_name, description: desc ?? o.description }); toast("Saved"); })}>Save</Button>
          </div>
          <Box title="Rename"><div className="row" style={{ padding: 14, gap: 8 }}>
            <Input aria-label="New name" value={newSlug} onChange={(e) => setNewSlug(e.target.value.toLowerCase())} placeholder={o.slug} />
            <Button disabled={!newSlug} onClick={() => run(async () => { await api("POST", `/orgs/${o.slug}/rename`, { slug: newSlug }); toast(`Renamed to ${newSlug}`); navigate(`/${newSlug}/-/settings/organization`); })}>Rename</Button>
          </div><p className="hint" style={{ padding: "0 14px 14px" }}>The old name keeps redirecting for 90 days.</p></Box>
          <DangerZone actions={[{ id: "delete", title: "Delete this Organization", help: "Deletes its Repositories and Teams. This cannot be undone.", button: "Delete", confirmName: o.slug,
            onConfirm: () => void run(async () => { await api("DELETE", `/orgs/${o.slug}`); navigate("/"); }) }]} />
        </>}
        {section === "labels" && <Box title="Organization labels"><OrgLabelsPanel org={o.slug} /></Box>}
        {empty && <Box title={TITLES[section]!}><EmptyState title={empty[0]} hint={empty[1]} /></Box>}
      </SettingsLayout>
    </div>
  );
}
