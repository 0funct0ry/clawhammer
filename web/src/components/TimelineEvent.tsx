import { Ev } from "../parts/Ev";
import { ago } from "../lib/browse";
import { eventText, parseEvent, type IssueComment } from "../lib/issues";

const ICON: Record<string, string> = { labeled: "🏷", unlabeled: "🏷", assigned: "👤", unassigned: "👤", renamed: "✎", closed: "●", reopened: "○", merged: "⎇", head_updated: "↑", base_changed: "⇄", ready_for_review: "◎", converted_to_draft: "◌", head_deleted: "✕", reviewed: "✎", review_requested: "◎", review_dismissed: "✕", suggestions_applied: "±" };

/** One timeline row for a non-comment entry (label, assignment, rename, close, reopen, and Pull Request merge, push, base change, draft and branch-deleted events), as "<actor> <what> <age>". */
export function TimelineEvent({ c }: { c: IssueComment }) {
  const e = parseEvent(c.event);
  return <Ev icon={ICON[e.type] ?? "•"}><b style={{ fontWeight: 600 }}>{c.author.slug}</b> {eventText(e)} <span className="hint">{ago(c.created_at)}</span></Ev>;
}
