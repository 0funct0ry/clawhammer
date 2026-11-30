import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Delivery } from "../lib/webhooks";

const tone = (s: string) => (s === "success" ? "ok" : s === "failed" ? "err" : s === "retrying" ? "bronze" : "ghost") as "ok" | "err" | "bronze" | "ghost";

/**
 * Recent deliveries of one Webhook (`base` is the Webhook's API path). Each row expands to the sent
 * request (headers including the signature, body) and the response (status, headers, body excerpt),
 * all rendered as escaped text. "Redeliver" re-sends the stored body once and reloads the log.
 */
export function WebhookDeliveries({ base }: { base: string }) {
  const [items, setItems] = useState<Delivery[] | null>(null);
  const [open, setOpen] = useState<Record<string, Delivery | undefined>>({});
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ items: Delivery[] }>("GET", `${base}/deliveries`).then((r) => setItems(r.items), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const expand = async (d: Delivery) => {
    if (open[d.id]) { setOpen((o) => ({ ...o, [d.id]: undefined })); return; }
    try { const full = await api<Delivery>("GET", `${base}/deliveries/${d.id}`); setOpen((o) => ({ ...o, [d.id]: full })); } catch (e) { setErr(errorText(e)); }
  };
  const redeliver = async (d: Delivery) => {
    try { const r = await api<Delivery>("POST", `${base}/deliveries/${d.id}/redeliver`); toast(`Redelivered: ${r.status}`); await load(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <div style={{ padding: "6px 14px" }}>
      {err && <p role="alert" style={{ color: "var(--destructive)" }}>{err}</p>}
      {items && items.length === 0 && <p className="hint">No deliveries yet. Use “Test” to send a ping.</p>}
      {items?.map((d) => {
        const full = open[d.id];
        return (
          <div key={d.id} style={{ borderTop: "1px solid var(--border)", padding: "6px 0" }}>
            <div className="row" style={{ justifyContent: "space-between" }}>
              <button type="button" className="btn" aria-expanded={!!full} onClick={() => expand(d)}>{d.event_type}</button>
              <span><Chip tone={tone(d.status)}>{d.status}</Chip> {d.response_status > 0 && <code>{d.response_status}</code>} <span className="hint">{d.latency_ms} ms · attempt {d.attempt} · {new Date(d.created_at).toLocaleString()}</span></span>
              <Button aria-label={`Redeliver ${d.event_type}`} onClick={() => redeliver(d)}>Redeliver</Button>
            </div>
            {d.error && <p className="hint">{d.error}</p>}
            {full && (
              <div>
                <h4>Request</h4>
                <pre>{Object.entries(full.request_headers ?? {}).map(([k, v]) => `${k}: ${v}`).join("\n")}</pre>
                <pre>{full.request_body}</pre>
                <h4>Response</h4>
                <pre>{Object.entries(full.response_headers ?? {}).map(([k, v]) => `${k}: ${v}`).join("\n")}</pre>
                <pre>{full.response_body_excerpt}</pre>
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
}
