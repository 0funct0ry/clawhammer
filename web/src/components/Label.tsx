import { LBL } from "../mock/data";

/** Issue label (mockup `.lbl`): text, border and tint derived from the label's colour. `color` (hex, with or without `#`) overrides the mock palette for real labels. */
export function Label({ name, color }: { name: string; color?: string }) {
  const c = color ? `#${color.replace(/^#/, "")}` : LBL[name] ?? "#647081";
  return <span className="lbl" style={{ color: c, borderColor: `${c}55`, background: `${c}14` }}>{name}</span>;
}
