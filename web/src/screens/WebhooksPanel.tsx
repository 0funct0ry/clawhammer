import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Delivery, Webhook } from "../lib/webhooks";
import { DeleteWebhookDialog } from "./DeleteWebhookDialog";
import { WebhookDeliveries } from "./WebhookDeliveries";
import { WebhookDialog } from "./WebhookDialog";

/**
 * Settings › Webhooks for a Repository (`base` = `/repos/{o}/{r}`) or an Organization (`/orgs/{org}`).
 * Lists Webhooks with a status chip; an auto-disabled Webhook shows a banner with its reason and a
 * "Re-enable" button. Each row offers Test (a synchronous ping whose result is toasted), Edit, Deliveries
 * and Delete. The server refuses non-admins, and the refusal is shown inline.
 */
export function WebhooksPanel({ base }: { base: string }) {
  const [hooks, setHooks] = useState<Webhook[] | null>(null);
  const [err, setErr] = useState("");
  const [editing, setEditing] = useState<Webhook | null | undefined>(undefined); // undefined = closed, null = new
  const [deleting, setDeleting] = useState<Webhook | null>(null);
  const [showLog, setShowLog] = useState<string>("");
  const load = useCallback(() => api<{ items: Webhook[] }>("GET", `${base}/webhooks`).then((r) => setHooks(r.items), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const test = async (h: Webhook) => {
    try { const d = await api<Delivery>("POST", `${base}/webhooks/${h.id}/tests`); toast(d.status === "success" ? `Ping delivered (${d.response_status})` : `Ping failed: ${d.error || d.response_status}`); if (showLog === h.id) setShowLog(""), setTimeout(() => setShowLog(h.id), 0); } catch (e) { setErr(errorText(e)); }
  };
  const reenable = async (h: Webhook) => {
    try { await api("PATCH", `${base}/webhooks/${h.id}`, { url: h.url, format: h.format, content_type: h.content_type, events: h.events, branch_filter: h.branch_filter, name: h.name, active: true }); toast("Webhook re-enabled"); await load(); } catch (e) { setErr(errorText(e)); }
  };
  const remove = async (h: Webhook) => {
    try { await api("DELETE", `${base}/webhooks/${h.id}`); toast("Webhook deleted"); setDeleting(null); await load(); } catch (e) { setErr(errorText(e)); setDeleting(null); }
  };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">A Webhook sends a signed HTTP request to another service when an Event happens.</span>
        <Button variant="pri" onClick={() => setEditing(null)}>Add Webhook</Button>
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {hooks && hooks.length === 0 && <EmptyState title="No Webhooks yet" hint="Add a Webhook to notify Slack, Discord, Mattermost or your own service." />}
      {hooks?.map((h) => (
        <div key={h.id} style={{ borderTop: "1px solid var(--border)" }}>
          {!h.active && h.disabled_reason && (
            <div role="alert" className="row" style={{ padding: "8px 14px", justifyContent: "space-between", background: "var(--secondary)" }}>
              <span>Disabled: {h.disabled_reason}</span>
              <Button onClick={() => reenable(h)}>Re-enable</Button>
            </div>
          )}
          <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
            <div>
              <strong>{h.name || h.url}</strong> <Chip tone={h.active ? "ok" : "err"}>{h.active ? "active" : "disabled"}</Chip> <Chip>{h.format}</Chip>
              {!h.secret_set && <Chip tone="bronze" title="Requests are not signed">no secret</Chip>}
              <div className="hint"><code>{h.url}</code> · {h.events.join(", ")}</div>
            </div>
            <div className="row">
              <Button aria-label={`Test ${h.name || h.url}`} onClick={() => test(h)}>Test</Button>
              <Button aria-label={`Deliveries of ${h.name || h.url}`} onClick={() => setShowLog(showLog === h.id ? "" : h.id)}>Deliveries</Button>
              <Button aria-label={`Edit ${h.name || h.url}`} onClick={() => setEditing(h)}>Edit</Button>
              <Button aria-label={`Delete ${h.name || h.url}`} onClick={() => setDeleting(h)}>Delete</Button>
            </div>
          </div>
          {showLog === h.id && <WebhookDeliveries base={`${base}/webhooks/${h.id}`} />}
        </div>
      ))}
      <WebhookDialog open={editing !== undefined} base={base} hook={editing ?? null} onClose={() => setEditing(undefined)} onSaved={() => { setEditing(undefined); toast("Webhook saved"); void load(); }} />
      <DeleteWebhookDialog hook={deleting} onClose={() => setDeleting(null)} onConfirm={remove} />
    </div>
  );
}
