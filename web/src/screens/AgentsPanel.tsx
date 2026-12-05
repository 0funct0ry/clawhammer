import { useCallback, useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { Who } from "../components/Who";
import { Switch } from "../components/ui/Switch";
import { api } from "../lib/api";
import { agentPath, type Agent } from "../lib/agents";
import { errorText } from "../lib/errorText";
import { Link } from "../router/Link";
import { CreateAgentDialog } from "./CreateAgentDialog";
import { TokenSecretDialog } from "./TokenSecretDialog";

/**
 * Agents of one owner: Organization settings › Agents (`org` set) or Account settings › Agents
 * (personal Agents and those you sponsor). Lists Agents with Sponsor, client and state, opens the
 * create wizard (token revealed once afterwards) and, for owners, holds the "Agents on" switch of
 * the Organization or account. `me` is the signed-in username (default Sponsor).
 */
export function AgentsPanel({ org, me, canManage = true }: { org?: string; me: string; canManage?: boolean }) {
  const [agents, setAgents] = useState<Agent[] | null>(null);
  const [enabled, setEnabled] = useState(true);
  const [err, setErr] = useState("");
  const [creating, setCreating] = useState(false);
  const [secret, setSecret] = useState<string | null>(null);
  const base = org ? `/orgs/${org}` : "/user";
  const load = useCallback(() => api<{ agents: Agent[]; enabled: boolean }>("GET", `${base}/agents`).then((r) => { setAgents(r.agents); setEnabled(r.enabled); }, (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const flip = async (v: boolean) => { try { await api("PUT", `${base}/agent-settings`, { enabled: v }); setEnabled(v); } catch (e) { setErr(errorText(e)); } };
  return (
    <Box title="Agents" right={canManage && <Button variant="pri" onClick={() => setCreating(true)} disabled={!enabled}>New Agent</Button>}>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {canManage && <div className="row" style={{ padding: "10px 14px", gap: 10 }}>
        <Switch label="Agents enabled" checked={enabled} onChange={flip} />
        <span className="hint">{org ? "Let this Organization's owners create Agents and let them act." : "Let you create Agents for your account and let them act."} Turning it off stops every Agent here.</span>
      </div>}
      {agents && agents.length === 0 && <EmptyState title="No Agents yet" hint="An Agent is a Principal with a Sponsor who is accountable for what it does." />}
      {agents && agents.length > 0 && (
        <table className="t">
          <thead><tr><th>Agent</th><th>Sponsor</th><th>Client</th><th>State</th></tr></thead>
          <tbody>{agents.map((a) => (
            <tr key={a.id}><td><Link to={agentPath(a)}><Who k={a.slug} agent /></Link></td><td>@{a.sponsor}</td><td>{a.client}</td><td>{a.paused ? "paused" : "active"}</td></tr>
          ))}</tbody>
        </table>
      )}
      <CreateAgentDialog open={creating} org={org} me={me} onClose={() => setCreating(false)} onCreated={(_, s) => { setCreating(false); setSecret(s); void load(); }} />
      <TokenSecretDialog secret={secret} onClose={() => setSecret(null)} />
    </Box>
  );
}
