import { person } from "../mock/data";

const PALETTE = ["#2F64C8", "#23804A", "#9C5A26", "#A87E12", "#B8467A", "#2B8A8A"];
const hue = (s: string) => PALETTE[[...s].reduce((a, c) => a + c.charCodeAt(0), 0) % PALETTE.length];

/**
 * Initials avatar (mockup `.av`). Users are round in their colour; Agents are violet rounded squares with two letters.
 * `sm` is 18px. `name` supplies the display name for real accounts that are not in the mock data (colour is derived from the handle).
 */
export function Avatar({ who, sm, size, name }: { who: string; sm?: boolean; size?: number; name?: string }) {
  const p = person(who);
  const agent = !!p?.agent;
  const full = p?.name ?? name ?? who;
  const ini = agent ? who.slice(0, 2).toUpperCase() : full.split(" ").map((w) => w[0]).join("").slice(0, 2).toUpperCase();
  const style: React.CSSProperties = { background: p?.color ?? (p ? "var(--violet)" : hue(who)) };
  if (size) Object.assign(style, { width: size, height: size, fontSize: Math.round(size * 0.38) });
  return <span className={`av${sm ? " sm" : ""}${agent ? " agent" : ""}`} style={style} title={full}>{ini}</span>;
}
