import { useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Input } from "../components/Input";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { useShowAgents } from "../lib/agentFeatures";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { useRepo } from "../lib/useRepo";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { CollaboratorsPanel } from "./CollaboratorsPanel";
import { DeployKeysPanel } from "./DeployKeysPanel";
import { ProtectionPanel } from "./ProtectionPanel";
import { NotFound } from "./NotFound";
import { SettingsPolicy } from "./SettingsPolicy";
import { TransferRepoDialog } from "./TransferRepoDialog";
import { VisibilityDialog } from "./VisibilityDialog";

const SECTIONS: [string, string][] = [["general", "General"], ["access", "Access"], ["protection", "Protection"], ["pipelines", "Pipelines"], ["mirrors", "Mirrors"], ["webhooks", "Webhooks"]];

/** Repository settings (mockup `V.policy` layout): section nav on the left; Agents and policy* is the mockup's design, the other sections follow its box/table style. */
export function RepoSettings({ owner, repo, section = "general" }: { owner: string; repo: string; section?: string }) {
  const [agents] = useShowAgents();
  const info = useRepo(owner, repo);
  const [visOpen, setVisOpen] = useState(false);
  const [moveOpen, setMoveOpen] = useState(false);
  const [vis, setVis] = useState<string | null>(null);
  const [desc, setDesc] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState<string | null>(null);
  const visibility = vis ?? info.data?.repo.visibility ?? "";
  const save = () => {
    if (desc === null) return;
    setSaving(true);
    api("PATCH", `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}`, { description: desc })
      .then(() => { toast("Saved"); setSaved(desc); })
      .catch((e) => toast(errorText(e)))
      .finally(() => setSaving(false));
  };
  if (section === "agents" && !agents) return <NotFound agentOff />;
  const b = `/${owner}/${repo}/settings`;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="settings" visibility={vis ?? undefined} />
      <div className="grid2" style={{ gridTemplateColumns: "190px 1fr" }}>
        <aside className="side"><section>
          {SECTIONS.map(([id, l]) => <Link key={id} to={`${b}/${id}`} className={`nav${section === id ? " on" : ""}`}>{l}</Link>)}
          {agents && <Link to={`${b}/agents`} className={`nav${section === "agents" ? " on" : ""}`}>Agents and policy</Link>}
        </section></aside>
        <div>
          {section === "agents" && <SettingsPolicy />}
          {section === "general" && <>
            <h2 className="h1" style={{ fontSize: 17 }}>General</h2>
            <div className="form" style={{ marginTop: 14 }}>
              <div className="field"><label>Repository name</label><code>{repo}</code> <span className="hint">Rename it with Transfer below.</span></div>
              {info.data && <div className="field"><label htmlFor="s-desc">Description</label><Input id="s-desc" value={desc ?? info.data.repo.description} onChange={(e) => setDesc(e.target.value)} /></div>}
              <div className="field"><label>Default branch</label><code>{info.data?.repo.default_branch ?? "main"}</code></div>
              <div><Button variant="pri" disabled={desc === null || desc === saved || saving} onClick={save}>Save</Button></div>
            </div>
            <Box title="Danger zone" style={{ marginTop: 18, borderColor: "var(--destructive)" }}><div className="list">
              <div>Change visibility <span className="hint">Currently {visibility}</span><span className="end"><Button sm onClick={() => setVisOpen(true)}>Change</Button></span></div>
              <div>Transfer or rename <span className="hint">Old URLs redirect for 90 days</span><span className="end"><Button sm onClick={() => setMoveOpen(true)}>Transfer</Button></span></div>
              <div>Archive this Repository <span className="hint">Read-only everywhere</span><span className="end"><Button sm onClick={() => toast("Archive arrives in M11")}>Archive</Button></span></div>
            </div></Box>
          </>}
          {section === "access" && <div className="stack"><Box title="Access" right="Users and Teams"><CollaboratorsPanel owner={owner} repo={repo} orgOwned={info.data?.repo.owner_kind === "org"} /></Box><Box title="Deploy keys" right="SSH keys for one Repository"><DeployKeysPanel owner={owner} repo={repo} /></Box></div>}
          {section === "protection" && <Box title="Protection rules" right="Branches and tags"><ProtectionPanel owner={owner} repo={repo} /></Box>}
          {section === "pipelines" && <Box title="Secrets and Variables"><EmptyState title="No Secrets or Variables yet" hint="Secrets and Variables are passed to this Repository's Pipelines. They can be added once Pipelines are available." /></Box>}
          {section === "mirrors" && <Box title="Mirrors"><div className="empty">No Mirrors yet. Add a push or pull Mirror to keep another remote in sync.</div></Box>}
          {section === "webhooks" && <Box title="Webhooks"><EmptyState title="No Webhooks yet" hint="A Webhook sends an HTTP request to another service when an Event happens in this Repository." /></Box>}
        </div>
      </div>
      <VisibilityDialog open={visOpen} owner={owner} repo={repo} current={visibility} onClose={() => setVisOpen(false)} onChanged={setVis} />
      <TransferRepoDialog open={moveOpen} owner={owner} repo={repo} onClose={() => setMoveOpen(false)} />
    </div>
  );
}
