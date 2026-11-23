/** Issue label (mockup `.lbl`): text, border and tint derived from the label's colour (hex, with or without `#`); grey when none is given. */
export function Label({ name, color }: { name: string; color?: string }) {
  const c = color ? `#${color.replace(/^#/, "")}` : "#647081";
  return <span className="lbl" style={{ color: c, borderColor: `${c}55`, background: `${c}14` }}>{name}</span>;
}
