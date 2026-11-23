import type { AgentsCard } from "../lib/browse";
import { Chip } from "./Chip";
import { Link } from "../router/Link";

/**
 * The Agent context card on Repository home (SPEC §8.3): the first lines of the nearest AGENTS.md
 * with a link to open it. Shown regardless of whether agent features are enabled.
 */
export function AgentContextCard({ card, base, refName }: { card: AgentsCard; base: string; refName: string }) {
  return (
    <div className="box" style={{ padding: "10px 12px", fontSize: 12, borderColor: "var(--agent)" }}>
      <div className="row" style={{ marginBottom: 4 }}><b>{card.path}</b><Chip tone="violet">read by agents</Chip></div>
      <pre className="mono" style={{ color: "var(--muted-foreground)", lineHeight: 1.55, margin: "0 0 6px", whiteSpace: "pre-wrap" }}>{card.preview}</pre>
      <Link to={`${base}/blob/${refName}/${card.path}`} style={{ fontSize: 12 }}>Open {card.path}</Link>
    </div>
  );
}
