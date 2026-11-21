import type { ReactNode } from "react";

/** CSS-only tooltip shown on hover or keyboard focus of `children`. */
export function Tooltip({ text, children }: { text: string; children: ReactNode }) {
  return <span className="tipw">{children}<span role="tooltip" className="tip">{text}</span></span>;
}
