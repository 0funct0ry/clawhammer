import { useShowAgents } from "../lib/agentFeatures";
import { Avatar } from "./Avatar";

/**
 * A Principal inline (mockup `who()`): Users as avatar + bold name; Agents (`agent`) as a violet
 * `.agentchip`. `name` is the display name when known, else the handle `k` is shown. With agent
 * features off an Agent renders as plain bold text.
 */
export function Who({ k, name, agent }: { k: string; name?: string; agent?: boolean }) {
  const [agentsOn] = useShowAgents();
  if (!agent) return <span className="row" style={{ display: "inline-flex", gap: 5 }}><Avatar who={k} name={name} sm /><b style={{ fontWeight: 600 }}>{name || k}</b></span>;
  if (!agentsOn) return <b style={{ fontWeight: 600 }}>{k}</b>;
  return <span className="agentchip"><Avatar who={k} agent />{k}</span>;
}
