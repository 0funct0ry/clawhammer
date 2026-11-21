import type { CSSProperties, ReactNode } from "react";

/**
 * Mockup `.box` panel. `title` renders the header row (bold unless `plain`),
 * `right` the muted right-aligned header text.
 */
export function Box({ title, right, plain, children, style, className = "" }: { title?: ReactNode; right?: ReactNode; plain?: boolean; children?: ReactNode; style?: CSSProperties; className?: string }) {
  return (
    <div className={`box ${className}`} style={style}>
      {title !== undefined && <header style={plain ? { fontWeight: 400 } : undefined}>{title}{right !== undefined && <span className="r">{right}</span>}</header>}
      {children}
    </div>
  );
}
