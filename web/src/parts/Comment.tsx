import type { ReactNode } from "react";

/** Comment card (mockup `.comment`): grey header row (author, time, extras) and a body. */
export function Comment({ head, children }: { head: ReactNode; children: ReactNode }) {
  return <div className="comment"><div className="hd">{head}</div><div className="bd">{children}</div></div>;
}
