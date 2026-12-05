const SettingsPolicy = lazy(() => import("./SettingsPolicy").then((m) => ({ default: m.SettingsPolicy })));
const MirrorsPanel = lazy(() => import("./MirrorsPanel").then((m) => ({ default: m.MirrorsPanel })));
const WebhooksPanel = lazy(() => import("./WebhooksPanel").then((m) => ({ default: m.WebhooksPanel })));
import { lazy, Suspense, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Input } from "../components/Input";
import { toast } from "../components/toastBus";
import { DangerZone } from "../components/ui/DangerZone";
import { FormRow } from "../components/ui/FormRow";
import { SettingsLayout, type SettingsGroup } from "../components/ui/SettingsLayout";
import { Switch } from "../components/ui/Switch";
import { setArchived, setTemplate } from "../lib/lifecycle";
import { useShowAgents } from "../lib/agentFeatures";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { useRepo } from "../lib/useRepo";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { RepoFeaturesForm } from "./RepoFeaturesForm";
import { RepoPullSettingsForm } from "./RepoPullSettingsForm";
import { CollaboratorsPanel } from "./CollaboratorsPanel";
import { RunnersPanel } from "./RunnersPanel";
import { CachesPanel } from "./CachesPanel";
import { CiEntriesPanel } from "./CiEntriesPanel";
import { DeployKeysPanel } from "./DeployKeysPanel";
import { ProtectionPanel } from "./ProtectionPanel";
import { NotFound } from "./NotFound";
import { TransferRepoDialog } from "./TransferRepoDialog";
import { VisibilityDialog } from "./VisibilityDialog";

const GROUPS: SettingsGroup[] = [
  { items: [{ id: "repository", label: "Repository" }, { id: "collaborators", label: "Collaborators" }] },
  { heading: "Code", items: [{ id: "branches", label: "Branches" }, { id: "tags", label: "Tags" }, { id: "deploy-keys", label: "Deploy keys" }] },
  { heading: "Integrations", items: [{ id: "webhooks", label: "Webhooks" }, { id: "mirrors", label: "Mirrors" }] },
  { heading: "Pipelines", items: [{ id: "secrets", label: "Secrets" }, { id: "variables", label: "Variables" }, { id: "caches", label: "Caches" }, { id: "runners", label: "Runners" }] },
  { heading: "Agents", items: [{ id: "agents", label: "Autonomy Policy", agentOnly: true }] },
];
const LEGACY: Record<string, string> = { general: "repository", access: "collaborators", protection: "branches", pipelines: "secrets" };
const TITLES: Record<string, [string, string]> = {
  repository: ["Repository", "Name, description and danger zone."], collaborators: ["Collaborators", "Teams and people with access."],
  branches: ["Branches", "Protection rules for branches."], tags: ["Tags", "Protection rules for tags."], "deploy-keys": ["Deploy keys", "SSH keys for one Repository."],
  webhooks: ["Webhooks", "Send an HTTP request when an Event happens."], mirrors: ["Mirrors", "Keep another remote in sync."],
  secrets: ["Secrets", "Passed to this Repository's Pipelines."], variables: ["Variables", "Plain values for Pipelines."], caches: ["Caches", "Saved files that speed up this Repository's Jobs."], runners: ["Runners", "Runners that can pick up this Repository's Jobs."],
  agents: ["Autonomy Policy", "What Agents may do here."],
};

/** Repository settings on SettingsLayout. Old section ids (general, access, protection) redirect to their new homes. */
export function RepoSettings({ owner, repo, section = "repository" }: { owner: string; repo: string; section?: string }) {
  const [agents] = useShowAgents();
  const navigate = useNavigate();
  const info = useRepo(owner, repo);
  const [visOpen, setVisOpen] = useState(false);
  const [moveOpen, setMoveOpen] = useState(false);
  const [tmpl, setTmpl] = useState<boolean | null>(null);
  const [vis, setVis] = useState<string | null>(null);
  const [desc, setDesc] = useState<string | null>(null);
  const [newName, setNewName] = useState("");
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState<string | null>(null);
  const b = `/${owner}/${repo}/settings`;
  if (LEGACY[section]) { navigate(`${b}/${LEGACY[section]}`, { replace: true }); return null; }
  if (!TITLES[section] || (section === "agents" && !agents)) return <NotFound agentOff={section === "agents"} />;
  const archived = !!info.data?.repo.is_archived;
  const visibility = vis ?? info.data?.repo.visibility ?? "";
  const enc = `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}`;
  const save = () => {
    if (desc === null) return;
    setSaving(true);
    api("PATCH", enc, { description: desc }).then(() => { toast("Saved"); setSaved(desc); }).catch((e) => toast(errorText(e))).finally(() => setSaving(false));
  };
  const [title, description] = TITLES[section]!;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="settings" visibility={vis ?? undefined} />
      <SettingsLayout groups={GROUPS} base={b} active={section} agents={agents} title={title} description={description}>
        {section === "agents" && <Suspense fallback={null}><SettingsPolicy owner={owner} repo={repo} /></Suspense>}
        {section === "repository" && <>
          <div>
            {info.data && <FormRow label="Description" htmlFor="s-desc"><Input id="s-desc" value={desc ?? info.data.repo.description} onChange={(e) => setDesc(e.target.value)} /></FormRow>}
            <FormRow label="Default branch"><code>{info.data?.repo.default_branch ?? "main"}</code></FormRow>
            <FormRow label="Rename" help="Old URLs redirect for 90 days." htmlFor="s-name">
              <div className="row"><Input id="s-name" value={newName} placeholder={repo} onChange={(e) => setNewName(e.target.value)} />
                <Button disabled={!newName || newName === repo} onClick={() => api("POST", `${enc}/rename`, { name: newName }).then(() => navigate(`/${owner}/${newName}/settings`)).catch((e) => toast(errorText(e)))}>Rename</Button></div>
            </FormRow>
            {info.data && <FormRow label="Template Repository" help="Let people create new Repositories from this one with “Use this template”."><Switch label="Template Repository" checked={tmpl ?? !!info.data.repo.is_template} onChange={(v) => setTemplate(owner, repo, v).then(() => { setTmpl(v); toast(v ? "Now a template" : "No longer a template"); }).catch((e) => toast(errorText(e)))} /></FormRow>}
            <div><Button variant="pri" disabled={desc === null || desc === saved || saving} onClick={save}>Save</Button></div>
          </div>
          <Box title="Features"><div className="px-3"><RepoFeaturesForm owner={owner} repo={repo} /></div></Box>
          <Box title="Pull Requests"><div className="px-3 pb-3"><RepoPullSettingsForm owner={owner} repo={repo} /></div></Box>
          <DangerZone actions={[
            { id: "vis", title: "Change visibility", help: `Currently ${visibility}`, button: "Change", confirmName: `${owner}/${repo}`, confirmLabel: "Change visibility", onConfirm: () => setVisOpen(true) },
            { id: "transfer", title: "Transfer this Repository", help: "Old URLs redirect for 90 days", button: "Transfer", confirmName: `${owner}/${repo}`, confirmLabel: "Continue", onConfirm: () => setMoveOpen(true) },
            { id: "archive", title: archived ? "Unarchive this Repository" : "Archive this Repository", help: archived ? "Make it writable again" : "Read-only everywhere. You can unarchive later.", button: archived ? "Unarchive" : "Archive", confirmName: `${owner}/${repo}`, confirmLabel: archived ? "Unarchive" : "Archive",
              onConfirm: () => setArchived(owner, repo, !archived).then(() => { toast(archived ? "Unarchived" : "Archived"); window.location.reload(); }).catch((e) => toast(errorText(e))) },
            { id: "delete", title: "Delete this Repository", help: "Hidden at once; a site administrator can restore it for 7 days", button: "Delete", confirmName: `${owner}/${repo}`, onConfirm: () => api("DELETE", enc).then(() => navigate("/")).catch((e) => toast(errorText(e))) },
          ]} />
        </>}
        {section === "collaborators" && <Box title="Access" right="Users and Teams"><CollaboratorsPanel owner={owner} repo={repo} orgOwned={info.data?.repo.owner_kind === "org"} /></Box>}
        {section === "branches" && <Box title="Branch protection"><ProtectionPanel owner={owner} repo={repo} kind="branch" /></Box>}
        {section === "tags" && <Box title="Tag protection"><ProtectionPanel owner={owner} repo={repo} kind="tag" /></Box>}
        {section === "deploy-keys" && <Box title="Deploy keys"><DeployKeysPanel owner={owner} repo={repo} /></Box>}
        {section === "webhooks" && <Box title="Webhooks"><Suspense fallback={null}><WebhooksPanel base={enc} /></Suspense></Box>}
        {section === "mirrors" && <Box title="Mirrors"><Suspense fallback={null}><MirrorsPanel base={enc} /></Suspense></Box>}
        {(section === "secrets" || section === "variables") && <Box title={title}><CiEntriesPanel base={enc} kind={section} ownerSettingsHref={info.data?.repo.owner_kind === "org" ? `/${owner}/-/settings/${section}` : `/settings/${section}`} /></Box>}
        {section === "caches" && <Box title="Caches"><CachesPanel owner={owner} repo={repo} /></Box>}
        {section === "runners" && <Box title="Runners"><RunnersPanel base={enc} /></Box>}
      </SettingsLayout>
      <VisibilityDialog open={visOpen} owner={owner} repo={repo} current={visibility} onClose={() => setVisOpen(false)} onChanged={setVis} />
      <TransferRepoDialog open={moveOpen} owner={owner} repo={repo} onClose={() => setMoveOpen(false)} />
    </div>
  );
}
