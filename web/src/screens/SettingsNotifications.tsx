import { useEffect, useState } from "react";
import { toast } from "../components/toastBus";
import { Switch } from "../components/ui/Switch";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { REASON_LABELS } from "../lib/notifications";

/**
 * Settings › Notifications: one row per reason with a Web switch (saved on change) and a disabled Email switch
 * ("Email arrives in v1.1"). Repository Watch levels are set from each Repository's Watch menu.
 */
export function SettingsNotifications() {
  const [reasons, setReasons] = useState<Record<string, boolean> | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => { api<{ reasons: Record<string, boolean> }>("GET", "/user/notification_settings").then((r) => setReasons(r.reasons), (e) => setErr(errorText(e))); }, []);
  const set = async (k: string, on: boolean) => {
    setReasons((r) => ({ ...(r ?? {}), [k]: on }));
    try { await api("PUT", "/user/notification_settings", { reasons: { [k]: on } }); toast("Saved"); } catch (e) { setErr(errorText(e)); setReasons((r) => ({ ...(r ?? {}), [k]: !on })); }
  };
  return (
    <div>
      {err && <p role="alert" className="text-destructive">{err}</p>}
      {reasons && (
        <table className="t" aria-label="Notification preferences">
          <thead><tr><th>Event</th><th>Web</th><th title="Email arrives in v1.1">Email</th></tr></thead>
          <tbody>{Object.entries(REASON_LABELS).map(([k, label]) => (
            <tr key={k}><td>{label}</td>
              <td><Switch label={`${label} on the web`} checked={reasons[k] !== false} onChange={(v) => set(k, v)} /></td>
              <td><Switch label={`${label} by email`} checked={false} onChange={() => undefined} disabled /></td></tr>
          ))}</tbody>
        </table>
      )}
      <p className="hint">Email arrives in v1.1.</p>
    </div>
  );
}
