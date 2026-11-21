import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { Gauge } from "../components/Gauge";
import { StatusIcon } from "../components/StatusIcon";
import { toast } from "../components/toastBus";
import { useShowAgents } from "../lib/agentFeatures";
import { Link } from "../router/Link";
import { person } from "../mock/data";
import { NotFound } from "./NotFound";

/** Agent profile (mockup `V.agent`): identity header with Pause/Rotate token, recent activity incl. refusals with rule codes, tokens, and the Identity/Quota/Runaway guard sidebar. Absent when agent features are off. */
export function AgentProfile({ owner, slug }: { owner: string; slug: string }) {
  const [agents] = useShowAgents();
  const p = person(slug);
  if (!agents || !p?.agent) return <NotFound agentOff={!agents} />;
  return (
    <div className="page">
      <div className="crumbs"><Link to={`/${owner}`}>{owner}</Link>/<Link to="/agents">Agents</Link>/<b>{slug}</b></div>
      <div className="row" style={{ gap: 12 }}>
        <Avatar who={slug} size={40} />
        <div><h1 className="h1">{slug} <Chip tone="violet">agent</Chip>{p.paused ? <Chip tone="err">paused</Chip> : <Chip tone="ok">active</Chip>}</h1><p className="sub">Sponsored by {person(p.sponsor!)?.name}. Fixes small, well-scoped backend bugs.</p></div>
        <span style={{ flex: 1 }} />
        <Button onClick={() => toast(`${slug} paused; tokens return 423 until resumed`)}>Pause</Button><Button onClick={() => toast("New token shown once; old token revoked")}>Rotate token</Button>
      </div>
      <div className="grid2" style={{ marginTop: 18 }}>
        <div>
          <Box title="Recent activity"><div className="list" style={{ fontSize: 12.5 }}>
            <div><StatusIcon s="ok" /><span>push accepted to <code>agent/scout/42-retry-backoff</code>, 2 commits</span><span className="end">6m</span></div>
            <div><StatusIcon s="err" /><span>push refused <code>policy.path.protected</code>: <code>Dockerfile</code> needs a Pull Request approved by a User</span><span className="end">2h</span></div>
            <div><StatusIcon s="ok" /><span>Lease claimed on #42 (30 m)</span><span className="end">2h</span></div>
            <div><StatusIcon s="err" /><span>tool call refused <code>lease.conflict</code>: #51 is leased by fixer for 7 more minutes</span><span className="end">3h</span></div>
            <div><StatusIcon s="ok" /><span>Pull Request #48 merged by Daniel Brooks</span><span className="end">4d</span></div>
          </div></Box>
          <Box title="Tokens" right="Agents cannot sign in to the web UI" style={{ marginTop: 14 }}><div className="list"><div><code>cwh_agt_Xe4…</code><span>laptop (Claude Code, stdio)</span><span className="end">last used 6 m ago, created 41 days ago</span></div></div></Box>
        </div>
        <aside className="side">
          <section><h5>Identity</h5><dl className="kv" style={{ gridTemplateColumns: "90px 1fr" }}><dt>Client</dt><dd>{p.client}</dd><dt>Model</dt><dd>{p.model}</dd><dt>Capabilities</dt><dd>read, comment, plans, PRs, push, runs, leases, trajectories</dd><dt>Tier</dt><dd><Chip tone="violet">{p.tier}</Chip> on atlas-api, suggest elsewhere</dd></dl></section>
          <section><h5>Quota today</h5>{([["API calls / hour", 1240, 3000], ["Pushes / hour", 4, 30], ["Runner minutes / day", 64, 120], ["Open PRs", 1, 5]] as const).map(([n, a, m]) => (
            <div key={n} style={{ marginBottom: 8, fontSize: 12 }}><div className="row"><span>{n}</span><span style={{ marginLeft: "auto" }} className="hint">{a} / {m}</span></div><Gauge value={a} max={m} /></div>
          ))}</section>
          <section><h5>Runaway guard</h5><span className="hint">Pauses after 4 Runs fail with the same fingerprint. Current streak: 1.</span></section>
        </aside>
      </div>
    </div>
  );
}
