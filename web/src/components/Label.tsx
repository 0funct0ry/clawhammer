import { LBL } from "../mock/data";

/** Issue label (mockup `.lbl`): text, border and tint derived from the label's colour. */
export function Label({ name }: { name: string }) {
  const c = LBL[name] ?? "#647081";
  return <span className="lbl" style={{ color: c, borderColor: `${c}55`, background: `${c}14` }}>{name}</span>;
}
