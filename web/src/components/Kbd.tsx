import type { CSSProperties, ReactNode } from "react";

/** Key cap (mockup `.kbd`) for hints, buttons and the shortcut sheet. */
export function Kbd({ children, style }: { children: ReactNode; style?: CSSProperties }) {
  return <kbd className="kbd" style={style}>{children}</kbd>;
}
