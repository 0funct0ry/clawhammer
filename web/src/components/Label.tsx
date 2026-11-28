/**
 * Issue label (mockup `.lbl`): border and tint come from the label's colour (hex, with or without `#`; grey when none is given).
 * The text colour is that colour mixed toward the foreground (`.lbl` in app.css), so any user-chosen colour stays readable (WCAG AA) in both themes.
 */
export function Label({ name, color }: { name: string; color?: string }) {
  const c = color ? `#${color.replace(/^#/, "")}` : "#647081";
  return <span className="lbl" style={{ "--lc": c, borderColor: `${c}55`, background: `${c}14` } as React.CSSProperties}>{name}</span>;
}
