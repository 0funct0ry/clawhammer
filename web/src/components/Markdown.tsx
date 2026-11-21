import type { ReactNode } from "react";

/**
 * Mockup `.md` prose container. M1 renders trusted mock React content passed as
 * children; server-side goldmark+bluemonday rendering replaces it in M5.
 */
export function Markdown({ children, style }: { children: ReactNode; style?: React.CSSProperties }) {
  return <div className="md" style={style}>{children}</div>;
}
