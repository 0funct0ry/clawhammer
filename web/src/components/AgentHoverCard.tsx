import { useState } from "react";
import { api } from "../lib/api";

interface Card { sponsor: string; client: string; provider: string; model: string; paused: boolean }

/**
 * Hover card of an Agent chip: client, provider/model, "sponsored by @sponsor" and its state.
 * `slug` is the Agent; `children` is the chip it wraps. The card opens on hover or keyboard
 * focus and fetches GET /principals/{slug} once, the first time it opens; a failed lookup shows
 * only the handle. It is role="tooltip" and referenced by `aria-describedby`.
 */
export function AgentHoverCard({ slug, children }: { slug: string; children: React.ReactNode }) {
  const [open, setOpen] = useState(false);
  const [card, setCard] = useState<Card | null | undefined>(undefined);
  const show = () => {
    setOpen(true);
    if (card === undefined) {
      setCard(null);
      api<Card & { kind: string }>("GET", `/principals/${encodeURIComponent(slug)}`).then((c) => setCard(c.kind === "agent" ? c : null), () => setCard(null));
    }
  };
  const id = `agent-card-${slug}`;
  return (
    <span className="agent-hover" style={{ position: "relative", display: "inline-flex" }} onMouseEnter={show} onMouseLeave={() => setOpen(false)} onFocus={show} onBlur={() => setOpen(false)} aria-describedby={open ? id : undefined}>
      {children}
      {open && (
        <span id={id} role="tooltip" className="box" style={{ position: "absolute", top: "100%", left: 0, zIndex: 60, marginTop: 4, padding: "8px 10px", minWidth: 200, fontSize: 12.5, fontWeight: 400 }}>
          <b>@{slug}</b> <span style={{ color: "var(--agent)" }}>agent</span>
          {card ? <>
            <span style={{ display: "block" }}>sponsored by @{card.sponsor}</span>
            <span style={{ display: "block" }}>{card.client}{card.provider || card.model ? ` · ${[card.provider, card.model].filter(Boolean).join("/")}` : ""}</span>
            {card.paused && <span style={{ display: "block", color: "var(--destructive)" }}>paused</span>}
          </> : <span style={{ display: "block" }}>Agent</span>}
        </span>
      )}
    </span>
  );
}
