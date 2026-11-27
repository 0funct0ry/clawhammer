import { EmptyState } from "../components/EmptyState";
import { Switch } from "../components/ui/Switch";

const ROWS = ["Participating (Issues and Pull Requests you are in)", "Watching (Repositories you watch)", "Mentions", "Review requests"];

/** Settings › Notifications: the matrix of events by channel, shown disabled until notifications ship (M16, agents M28). Nothing here is saved. */
export function SettingsNotifications() {
  return (
    <div>
      <EmptyState title="Notifications are not available yet" hint="Choose how you are told about activity once notifications ship." />
      <table className="t" aria-label="Notification preferences">
        <thead><tr><th>Event</th><th>Web</th><th>Email</th></tr></thead>
        <tbody>{ROWS.map((r) => <tr key={r}><td>{r}</td><td><Switch label={`${r} on the web`} checked={false} onChange={() => undefined} disabled /></td><td><Switch label={`${r} by email`} checked={false} onChange={() => undefined} disabled /></td></tr>)}</tbody>
      </table>
    </div>
  );
}
