import { person } from "../mock/data";
import { useShowAgents } from "../lib/agentFeatures";
import { Avatar } from "./Avatar";
import { Chip } from "./Chip";

/**
 * A Principal inline (mockup `who()`): Users as avatar + bold name; Agents as a
 * violet `.agentchip` with a hover/focus card (Sponsor, client, model, tier).
 * With agent features off an Agent renders as plain text.
 */
export function Who({ k }: { k: string }) {
  const [agentsOn] = useShowAgents();
  const p = person(k);
  if (!p) return <>{k}</>;
  if (!p.agent) return <span className="row" style={{ display: "inline-flex", gap: 5 }}><Avatar who={k} sm /><b style={{ fontWeight: 600 }}>{p.name}</b></span>;
  if (!agentsOn) return <b style={{ fontWeight: 600 }}>{k}</b>;
  return (
    <span className="agentchip" tabIndex={0}>
      <Avatar who={k} />{k}
      <span className="hc" role="tooltip">
        <span className="row" style={{ display: "flex", marginBottom: 6 }}><Avatar who={k} /><b>{k}</b><Chip tone="violet">agent</Chip>{p.paused && <Chip tone="err">paused</Chip>}</span>
        <span style={{ display: "grid", gridTemplateColumns: "70px 1fr", gap: "4px 10px" }}>
          <span className="hint">Sponsor</span><span>{person(p.sponsor!)?.name}</span>
          <span className="hint">Client</span><span>{p.client}</span>
          <span className="hint">Model</span><span>{p.model}</span>
          <span className="hint">Tier</span><span>{p.tier}</span>
        </span>
      </span>
    </span>
  );
}
