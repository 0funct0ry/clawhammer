import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { intervalLabel, type Mirror } from "../lib/migrations";
import { AddMirrorDialog } from "./AddMirrorDialog";
import { MirrorConfirmDialog, type MirrorAction } from "./MirrorConfirmDialog";

/**
 * Settings › Mirrors for a Repository (`base` = `/repos/{o}/{r}`). Each row shows direction, status, last sync,
 * the next sync and, for a failing Mirror, the error and the consecutive failures. Row actions: Sync now (ignores any
 * backoff), Disable/Enable, Convert (pull) or Remove, and Trust new key for an SSH push Mirror whose host key changed.
 */
export function MirrorsPanel({ base }: { base: string }) {
  const [items, setItems] = useState<Mirror[] | null>(null);
  const [err, setErr] = useState("");
  const [adding, setAdding] = useState(false);
  const [confirm, setConfirm] = useState<{ m: Mirror; action: MirrorAction } | null>(null);
  const load = useCallback(() => api<{ items: Mirror[] }>("GET", `${base}/mirrors`).then((r) => setItems(r.items), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const run = async (fn: () => Promise<unknown>, done: string) => { setErr(""); try { await fn(); toast(done); await load(); } catch (e) { setErr(errorText(e)); } };
  const sync = (m: Mirror) => run(() => api("POST", `${base}/mirrors/${m.id}/sync`), "Sync requested");
  const toggle = (m: Mirror) => run(() => api("PATCH", `${base}/mirrors/${m.id}`, { enabled: !m.enabled }), m.enabled ? "Mirror disabled" : "Mirror enabled");
  const doConfirmed = (a: MirrorAction) => {
    const m = confirm!.m; setConfirm(null);
    if (a === "remove") return run(() => api("DELETE", `${base}/mirrors/${m.id}`), "Mirror removed");
    if (a === "convert") return run(() => api("POST", `${base}/mirrors/${m.id}/convert`).then(() => window.location.reload()), "Converted");
    return run(() => api("POST", `${base}/mirrors/${m.id}/retrust`), "Host key will be re-pinned");
  };
  const hostKeyChanged = (m: Mirror) => /host key changed/i.test(m.last_error);
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">A pull Mirror follows another remote (read-only here). A push Mirror copies this Repository to another remote.</span>
        <Button variant="pri" onClick={() => setAdding(true)}>Add Mirror</Button>
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {items && items.length === 0 && <EmptyState title="No Mirrors yet" hint="Add a push or pull Mirror to keep another remote in sync." />}
      {items?.map((m) => (
        <div key={m.id} style={{ borderTop: "1px solid var(--border)", padding: "10px 14px" }}>
          <div className="row" style={{ justifyContent: "space-between" }}>
            <div>
              <Chip>{m.direction}</Chip> <Chip tone={m.status === "failed" ? "err" : m.enabled ? "ok" : "ghost"}>{m.enabled ? m.status : "disabled"}</Chip> <code>{m.url}</code>
              <div className="hint">{intervalLabel(m.interval)} · last sync {m.last_sync_at ? new Date(m.last_sync_at).toLocaleString() : "never"}{m.next_sync_at && m.enabled ? ` · next ${new Date(m.next_sync_at).toLocaleString()}` : ""}</div>
              {m.last_error && <div role="alert" style={{ color: "var(--destructive)" }}>{m.consecutive_failures} failed {m.consecutive_failures === 1 ? "sync" : "syncs"}: {m.last_error}</div>}
              {m.public_key && <div className="hint">Deploy key: <code>{m.public_key}</code></div>}
            </div>
            <div className="row">
              <Button aria-label={`Sync ${m.url} now`} onClick={() => sync(m)}>Sync now</Button>
              <Button aria-label={`${m.enabled ? "Disable" : "Enable"} ${m.url}`} onClick={() => toggle(m)}>{m.enabled ? "Disable" : "Enable"}</Button>
              {hostKeyChanged(m) && <Button onClick={() => setConfirm({ m, action: "retrust" })}>Trust new key</Button>}
              {m.direction === "pull" && <Button aria-label={`Convert ${m.url}`} onClick={() => setConfirm({ m, action: "convert" })}>Convert</Button>}
              <Button aria-label={`Remove ${m.url}`} onClick={() => setConfirm({ m, action: "remove" })}>Remove</Button>
            </div>
          </div>
        </div>
      ))}
      <AddMirrorDialog open={adding} base={base} onClose={() => setAdding(false)} onAdded={() => { setAdding(false); toast("Mirror added"); void load(); }} />
      <MirrorConfirmDialog action={confirm?.action ?? null} url={confirm?.m.url ?? ""} onClose={() => setConfirm(null)} onConfirm={doConfirmed} />
    </div>
  );
}
