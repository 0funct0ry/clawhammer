import { Ev } from "../parts/Ev";
import { ago } from "../lib/browse";
import { eventText, parseEvent, type IssueComment } from "../lib/issues";

const ICON: Record<string, string> = { labeled: "🏷", unlabeled: "🏷", assigned: "👤", unassigned: "👤", renamed: "✎", closed: "●", reopened: "○", merged: "⎇", head_updated: "↑", base_changed: "⇄", ready_for_review: "◎", converted_to_draft: "◌", head_deleted: "✕", reviewed: "✎", review_requested: "◎", review_dismissed: "✕", suggestions_applied: "±", locked: "🔒", lease_claimed: "⏱", lease_released: "⏱", lease_expired: "⏱", lease_broken: "⏱", plan_proposed: "▤", plan_approved: "▤", plan_changes_requested: "▤", plan_rejected: "▤", unlocked: "🔓", transferred: "→" };
const TONE: Record<string, string> = { closed: "var(--destructive)", reopened: "var(--success)", merged: "var(--agent)", labeled: "var(--info)", unlabeled: "var(--info)", locked: "var(--warning)", unlocked: "var(--warning)", reviewed: "var(--primary)", head_updated: "var(--primary)" };

/** One timeline row for a non-comment entry (label, assignment, rename, close, reopen, lock, transfer, and Pull Request merge, push, base change, draft and branch-deleted events; the dot is coloured by event type), as "<actor> <what> <age>". */
export function TimelineEvent({ c }: { c: IssueComment }) {
  const e = parseEvent(c.event);
  return <Ev icon={ICON[e.type] ?? "•"} color={TONE[e.type]}><b style={{ fontWeight: 600 }}>{c.author.slug}</b> {eventText(e)} <span className="hint">{ago(c.created_at)}</span></Ev>;
}
