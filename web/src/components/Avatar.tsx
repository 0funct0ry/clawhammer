import { person } from "../mock/data";

/** Initials avatar (mockup `.av`). Users are round in their colour; Agents are violet rounded squares with two letters. `sm` is 18px. */
export function Avatar({ who, sm, size }: { who: string; sm?: boolean; size?: number }) {
  const p = person(who);
  const agent = !!p?.agent;
  const ini = agent ? who.slice(0, 2).toUpperCase() : (p?.name ?? who).split(" ").map((w) => w[0]).join("").slice(0, 2).toUpperCase();
  const style: React.CSSProperties = { background: p?.color ?? "var(--violet)" };
  if (size) Object.assign(style, { width: size, height: size, fontSize: Math.round(size * 0.38) });
  return <span className={`av${sm ? " sm" : ""}${agent ? " agent" : ""}`} style={style} title={p?.name ?? who}>{ini}</span>;
}
