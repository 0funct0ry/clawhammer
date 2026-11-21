import type { CSSProperties, ReactNode } from "react";

/** Timeline event row (mockup `.ev`): a round icon and a muted sentence. */
export function Ev({ icon, color, children }: { icon: ReactNode; color?: string; children: ReactNode }) {
  const style: CSSProperties | undefined = color ? { color } : undefined;
  return <div className="ev"><span className="ic" style={style}>{icon}</span><span>{children}</span></div>;
}
