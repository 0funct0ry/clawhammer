import type { CSSProperties, ReactNode } from "react";

export type Tone = "ok" | "err" | "straw" | "bronze" | "violet" | "blue" | "ghost";

/** Mockup `.chip`: rounded status pill coloured by temper `tone` (`ghost` is outlined). */
export function Chip({ tone = "ghost", children, title, style }: { tone?: Tone; children: ReactNode; title?: string; style?: CSSProperties }) {
  return <span className={`chip ${tone}`} title={title} style={style}>{children}</span>;
}
