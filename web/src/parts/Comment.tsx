import type { ReactNode } from "react";

/**
 * Comment card (mockup `.cmt`): grey header row (author, time, extras) and a body. With `avatar` the card sits to the right of a
 * large avatar that rides on the timeline spine (`.tl` parent draws the line).
 */
export function Comment({ head, children, id, avatar }: { head: ReactNode; children: ReactNode; id?: string; avatar?: ReactNode }) {
  const card = <div className="comment" id={avatar ? undefined : id}><div className="hd">{head}</div><div className="bd">{children}</div></div>;
  return avatar ? <div className="cmt" id={id}><div className="cmt-av">{avatar}</div>{card}</div> : card;
}
