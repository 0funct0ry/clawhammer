import { useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { Gauge } from "../components/Gauge";
import { Input } from "../components/Input";
import { Who } from "../components/Who";
import { toast } from "../components/toastBus";
import { useShowAgents } from "../lib/agentFeatures";
import { Link } from "../router/Link";
import { useNavigate } from "../router/hooks";
import { person } from "../mock/data";
import { NotFound } from "./NotFound";

const ROWS: [string, number, number, number, number, string][] = [["scout", 1240, 3000, 64, 120, "active"], ["fixer", 310, 3000, 22, 120, "active"], ["warden", 3000, 3000, 120, 120, "paused"]];

/** Organization Agents (mockup `V.agents`): filter, New Agent, and a table with Sponsor, client, tier, quota gauges and status. Absent (404) when agent features are off. */
export function AgentsList() {
  const [agents] = useShowAgents();
  const navigate = useNavigate();
  const [q, setQ] = useState("");
  if (!agents) return <NotFound agentOff />;
  return (
    <div className="page">
      <div className="crumbs"><Link to="/northwind">northwind</Link>/<b>Agents</b></div>
      <h1 className="h1">Agents</h1>
      <p className="sub">Every Agent has a human Sponsor and can never do more than that Sponsor can.</p>
      <div className="row" style={{ margin: "14px 0" }}><Input style={{ maxWidth: 320 }} placeholder="Filter Agents" aria-label="Filter Agents" value={q} onChange={(e) => setQ(e.target.value)} /><span style={{ flex: 1 }} /><Button variant="pri" onClick={() => toast("New Agent: name, Sponsor, client, capabilities")}>New Agent</Button></div>
      <Box><table className="t">
        <thead><tr><th>Agent</th><th>Sponsor</th><th>Client</th><th>Tier</th><th>API calls / hour</th><th>Runner min / day</th><th>Status</th></tr></thead>
        <tbody>{ROWS.filter((r) => r[0].includes(q.toLowerCase())).map(([s, a, am, r, rm, st]) => {
          const p = person(s)!;
          return (
            <tr key={s} data-row="" onClick={() => navigate(`/northwind/-/agents/${s}`)} style={{ cursor: "pointer" }}>
              <td><Who k={s} /></td><td>{person(p.sponsor!)?.name}</td><td>{p.client}</td><td><Chip tone={p.tier === "act" ? "violet" : "ghost"}>{p.tier}</Chip></td>
              <td style={{ width: 150 }}>{a} / {am}<Gauge value={a} max={am} thresholds /></td><td style={{ width: 150 }}>{r} / {rm}<Gauge value={r} max={rm} thresholds /></td>
              <td>{st === "paused" ? <Chip tone="err">paused by runaway guard</Chip> : <Chip tone="ok">active</Chip>}</td>
            </tr>
          );
        })}</tbody>
      </table></Box>
    </div>
  );
}
