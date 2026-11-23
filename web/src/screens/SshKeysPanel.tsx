import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { SshKey } from "../lib/repos";
import { AddSshKeyDialog } from "./AddSshKeyDialog";
import { RemoveSshKeyDialog } from "./RemoveSshKeyDialog";

const when = (s: string | null) => (s ? new Date(s).toLocaleDateString() : "never");

/** Settings › SSH keys: lists the signed-in user's SSH public keys (title, fingerprint, added, last used), adds new ones and removes them after confirmation. */
export function SshKeysPanel() {
  const [keys, setKeys] = useState<SshKey[] | null>(null);
  const [err, setErr] = useState("");
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState<SshKey | null>(null);
  const load = useCallback(() => api<{ keys: SshKey[] }>("GET", "/user/keys").then((r) => setKeys(r.keys), (e) => setErr(errorText(e))), []);
  useEffect(() => { void load(); }, [load]);
  const remove = async (k: SshKey) => {
    try { await api("DELETE", `/user/keys/${k.id}`); toast(`Removed ${k.title}`); setRemoving(null); await load(); } catch (e) { setErr(errorText(e)); setRemoving(null); }
  };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">SSH keys let you clone and push over SSH without a password.</span>
        <Button variant="pri" onClick={() => setAdding(true)}>Add SSH key</Button>
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {keys && keys.length === 0 && <EmptyState title="No SSH keys yet" hint="Add a public key to use Git over SSH." />}
      {keys && keys.length > 0 && (
        <table className="t t-actions">
          <thead><tr><th>Title</th><th>Fingerprint</th><th>Added</th><th>Last used</th><th /></tr></thead>
          <tbody>{keys.map((k) => (
            <tr key={k.id}><td>{k.title}</td><td><code>{k.fingerprint}</code></td><td>{when(k.created_at)}</td><td>{when(k.last_used_at)}</td>
              <td><Button onClick={() => setRemoving(k)} aria-label={`Remove ${k.title}`}>Remove</Button></td></tr>
          ))}</tbody>
        </table>
      )}
      <AddSshKeyDialog open={adding} path="/user/keys" onClose={() => setAdding(false)} onAdded={() => { setAdding(false); toast("SSH key added"); void load(); }} />
      <RemoveSshKeyDialog sshKey={removing} onClose={() => setRemoving(null)} onConfirm={remove} />
    </div>
  );
}
