import { Checkbox } from "../components/ui/Checkbox";
import { Badge } from "../components/ui/Badge";
import { REASON_LABELS, type Notification } from "../lib/notifications";
import { Link } from "../router/Link";

/**
 * One inbox row: a select checkbox, an unread dot, the title linking to the subject, its reference,
 * the reason as a badge, a pin marker and the time. `active` marks the keyboard cursor row (j/k).
 */
export function NotificationRow({ n, selected, active, onSelect }: { n: Notification; selected: boolean; active: boolean; onSelect: (on: boolean) => void }) {
  return (
    <li data-active={active || undefined} className={`flex items-center gap-3 border-b border-border px-3 py-2 ${active ? "bg-accent" : ""}`}>
      <Checkbox aria-label={`Select ${n.title}`} checked={selected} onChange={(e) => onSelect(e.target.checked)} />
      <span aria-label={n.state === "unread" ? "Unread" : "Read"} className={`size-2 flex-none rounded-full ${n.state === "unread" ? "bg-primary" : "bg-transparent"}`} />
      <div className="min-w-0 flex-1">
        <Link to={n.url} className={`block truncate ${n.state === "unread" ? "font-semibold" : ""}`}>{n.title}</Link>
        <div className="truncate text-xs text-muted-foreground">{n.subject_ref}{n.actor ? ` · ${n.actor}` : ""}</div>
      </div>
      {n.pinned && <span title="Pinned" aria-label="Pinned">📌</span>}
      <Badge>{REASON_LABELS[n.reason] ?? n.reason}</Badge>
      <time className="flex-none text-xs text-muted-foreground" dateTime={n.updated_at}>{new Date(n.updated_at).toLocaleDateString()}</time>
    </li>
  );
}
