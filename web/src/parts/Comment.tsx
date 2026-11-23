import type { ReactNode } from "react";

/** Comment card (mockup `.comment`): grey header row (author, time, extras) and a body. */
export function Comment({ head, children, id }: { head: ReactNode; children: ReactNode; id?: string }) {
  return <div className="comment" id={id}><div className="hd">{head}</div><div className="bd">{children}</div></div>;
}
