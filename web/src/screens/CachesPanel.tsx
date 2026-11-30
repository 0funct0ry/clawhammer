import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { Dialog } from "../components/ui/Dialog";
import { api } from "../lib/api";
import { formatBytes, type CacheEntryJson } from "../lib/artifacts";
import { errorText } from "../lib/errorText";

interface CachesDoc { caches: CacheEntryJson[]; used_bytes: number; quota_bytes: number }

/**
 * Repository settings › Pipelines › Caches (admins): a usage bar against the quota, the entries
 * (key, scope, size, last used) with Delete, and "Delete all caches". Deletes ask in a dialog first.
 */
export function CachesPanel({ owner, repo }: { owner: string; repo: string }) {
  const base = `/repos/${owner}/${repo}/caches`;
  const [doc, setDoc] = useState<CachesDoc | null>(null);
  const [err, setErr] = useState("");
  const [confirm, setConfirm] = useState<{ id?: string; label: string } | null>(null);
  const load = useCallback(() => api<CachesDoc>("GET", base).then((d) => { setErr(""); setDoc(d); }, (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const remove = async () => {
    if (!confirm) return;
    try { await api("DELETE", confirm.id ? `${base}/${confirm.id}` : base); toast(confirm.id ? "Cache deleted" : "All caches deleted"); } catch (e) { setErr(errorText(e)); }
    setConfirm(null); await load();
  };
  const pct = doc && doc.quota_bytes > 0 ? Math.min(100, Math.round((doc.used_bytes / doc.quota_bytes) * 100)) : 0;
  return (
    <div>
      <div className="px-3.5 py-2.5 text-[13px]">
        <p className="m-0 mb-2 text-muted-foreground">Caches speed up Jobs. Each branch has its own; pull requests read the base branch&apos;s caches but never write them. Least recently used entries are evicted at the quota.</p>
        {doc && (
          <div>
            <div role="progressbar" aria-label="Cache usage" aria-valuenow={pct} aria-valuemin={0} aria-valuemax={100} className="h-2 overflow-hidden rounded bg-secondary"><div className="h-full bg-primary" style={{ width: `${pct}%` }} /></div>
            <p className="m-0 mt-1 text-xs">{formatBytes(doc.used_bytes)} of {formatBytes(doc.quota_bytes)} used</p>
          </div>
        )}
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {doc && doc.caches.length === 0 && <EmptyState title="No caches yet" hint="Add a cache block to a Job; the first successful Run saves one." />}
      {doc && doc.caches.length > 0 && (
        <>
          <table className="t t-actions">
            <thead><tr><th>Key</th><th>Scope</th><th>Size</th><th>Last used</th><th /></tr></thead>
            <tbody>{doc.caches.map((c) => (
              <tr key={c.id}><td><code>{c.key}</code></td><td><code>{c.scope}</code></td><td>{formatBytes(c.size)}</td><td>{new Date(c.last_used_at).toLocaleDateString()}</td>
                <td><Button onClick={() => setConfirm({ id: c.id, label: c.key })} aria-label={`Delete ${c.key}`}>Delete</Button></td></tr>
            ))}</tbody>
          </table>
          <div className="px-3.5 py-2.5"><Button onClick={() => setConfirm({ label: "all caches" })}>Delete all caches</Button></div>
        </>
      )}
      <Dialog open={confirm !== null} title={confirm?.id ? "Delete cache" : "Delete all caches"} onClose={() => setConfirm(null)} footer={<>
        <Button onClick={() => setConfirm(null)}>Cancel</Button>
        <Button variant="pri" onClick={remove}>{confirm?.id ? "Delete cache" : "Delete all"}</Button>
      </>}>
        <p className="m-0">The next Run that needs {confirm?.id ? <b>{confirm.label}</b> : "them"} will start cold and save a new cache.</p>
      </Dialog>
    </div>
  );
}
