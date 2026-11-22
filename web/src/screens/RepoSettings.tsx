import { useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { Input } from "../components/Input";
import { Table } from "../components/Table";
import { toast } from "../components/toastBus";
import { useShowAgents } from "../lib/agentFeatures";
import { useRepo } from "../lib/useRepo";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { CollaboratorsPanel } from "./CollaboratorsPanel";
import { DeployKeysPanel } from "./DeployKeysPanel";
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
  const visibility = vis ?? info.data?.repo.visibility ?? "private";
  if (section === "agents" && !agents) return <NotFound agentOff />;
  const b = `/${owner}/${repo}/settings`;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="settings" />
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
              <div className="field"><label htmlFor="s-name">Repository name</label><Input id="s-name" defaultValue={repo} /></div>
              <div className="field"><label htmlFor="s-desc">Description</label><Input id="s-desc" defaultValue="Core HTTP API and background workers" /></div>
              <div className="field"><label>Default branch</label><code>main</code></div>
              <div><Button variant="pri" onClick={() => toast("Saved (mock)")}>Save</Button></div>
            </div>
            <Box title="Danger zone" style={{ marginTop: 18, borderColor: "var(--err)" }}><div className="list">
              <div>Change visibility <span className="hint">Currently {visibility}</span><span className="end"><Button sm onClick={() => setVisOpen(true)}>Change</Button></span></div>
              <div>Transfer or rename <span className="hint">Old URLs redirect for 90 days</span><span className="end"><Button sm onClick={() => setMoveOpen(true)}>Transfer</Button></span></div>
              <div>Archive this Repository <span className="hint">Read-only everywhere</span><span className="end"><Button sm onClick={() => toast("Archive arrives in M11")}>Archive</Button></span></div>
            </div></Box>
          </>}
          {section === "access" && <div className="stack"><Box title="Access" right="Users and Teams"><CollaboratorsPanel owner={owner} repo={repo} orgOwned={info.data?.repo.owner_kind === "org"} /></Box><Box title="Deploy keys" right="SSH keys for one Repository"><DeployKeysPanel owner={owner} repo={repo} /></Box></div>}
          {section === "protection" && <Box title="Protection rules"><div className="list"><div><code>main</code><span className="hint">require Pull Request, 1 approval, signed commits, required check ci / test</span><span className="end"><Chip tone="bronze">matches main</Chip></span></div><div><code>release/*</code><span className="hint">no force push, no deletion</span><span className="end"><Chip tone="bronze">matches release/1.4</Chip></span></div></div></Box>}
          {section === "pipelines" && <Box title="Secrets and Variables"><Table rows={[["Secret", "DEPLOY_TOKEN", "updated 3 days ago"], ["Variable", "GO_VERSION", "1.23"]]} columns={[{ key: "k", header: "Kind", render: (r) => <Chip>{r[0]}</Chip> }, { key: "n", header: "Name", render: (r) => <code>{r[1]}</code> }, { key: "v", header: "Value", render: (r) => <span className="hint">{r[2]}</span> }]} /></Box>}
          {section === "mirrors" && <Box title="Mirrors"><div className="empty">No Mirrors yet. Add a push or pull Mirror to keep another remote in sync.</div></Box>}
          {section === "webhooks" && <Box title="Webhooks"><div className="list"><div><code>https://hooks.northwind.dev/clawhammer</code><span className="hint">json, push and pull_request</span><span className="end"><Chip tone="ok">200 OK</Chip></span></div></div></Box>}
        </div>
      </div>
      <VisibilityDialog open={visOpen} owner={owner} repo={repo} current={visibility} onClose={() => setVisOpen(false)} onChanged={setVis} />
      <TransferRepoDialog open={moveOpen} owner={owner} repo={repo} onClose={() => setMoveOpen(false)} />
    </div>
  );
}
