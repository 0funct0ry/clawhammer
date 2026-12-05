import { useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { QuotaGauges } from "../components/policy/QuotaGauges";
import { Who } from "../components/Who";
import { api } from "../lib/api";
import type { Agent } from "../lib/agents";
import { errorText } from "../lib/errorText";
import { useShowAgents } from "../lib/agentFeatures";
import { useApiGet } from "../lib/useApiGet";
import { AgentTokensPanel } from "./AgentTokensPanel";
import { NotFound } from "./NotFound";

/**
 * Agent profile (`/{owner}/-/agents/{slug}`, SPEC §19.3, agent features only): violet chip, "sponsored
 * by @sponsor", client and model, declared capabilities and state. Sponsors and owners also get
 * Pause/Resume and the Agent's tokens. Unknown Agents, and every slug while agent features are off, are 404.
 */
export function AgentProfile({ slug }: { owner: string; slug: string }) {
  const [agents] = useShowAgents();
  const [rev, setRev] = useState(0);
  const [err, setErr] = useState("");
  const r = useApiGet<{ agent: Agent; can_manage?: boolean }>(agents ? `/agents/${slug}?v=${rev}` : null);
  if (!agents) return <NotFound agentOff />;
  if (r.loading) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (!r.data) return <NotFound />;
  const a = r.data.agent;
  const toggle = async () => { setErr(""); try { await api("POST", `/agents/${a.slug}/${a.paused ? "resume" : "pause"}`, {}); setRev((n) => n + 1); } catch (e) { setErr(errorText(e)); } };
  return (
    <div className="page">
      <h1 className="h1"><Who k={a.slug} agent /></h1>
      <p className="sub">sponsored by @{a.sponsor} · {a.client}{a.provider || a.model ? ` · ${[a.provider, a.model].filter(Boolean).join("/")}` : ""}</p>
      {a.description && <p>{a.description}</p>}
      {err && <p role="alert" style={{ color: "var(--destructive)" }}>{err}</p>}
      <Box title="Status" right={r.data.can_manage && <Button onClick={toggle}>{a.paused ? "Resume" : "Pause"}</Button>}>
        <p style={{ padding: "0 14px" }}>{a.paused ? `Paused${a.pause_reason ? `: ${a.pause_reason}` : ""}. It cannot act until resumed.` : "Active."}</p>
      </Box>
      <Box title="Capabilities"><ul style={{ margin: 0, padding: "8px 14px 8px 32px" }}>{a.capabilities.map((c) => <li key={c}>{c}</li>)}</ul></Box>
      <QuotaGauges slug={a.slug} />
      {r.data.can_manage && <AgentTokensPanel slug={a.slug} />}
    </div>
  );
}
