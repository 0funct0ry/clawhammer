import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { SshKey } from "../lib/repos";
import { AddSshKeyDialog } from "./AddSshKeyDialog";
import { RemoveSshKeyDialog } from "./RemoveSshKeyDialog";

const when = (s: string | null) => (s ? new Date(s).toLocaleDateString() : "never");

/**
 * Repository settings › Access › Deploy keys: SSH keys that reach this one Repository only.
 * Each shows its title, fingerprint, a read-only or write chip and last use. Visible to
 * Repository admins; the server refuses everyone else (the panel then shows the error).
 */
export function DeployKeysPanel({ owner, repo }: { owner: string; repo: string }) {
  const base = `/repos/${owner}/${repo}/deploy_keys`;
  const [keys, setKeys] = useState<SshKey[] | null>(null);
  const [err, setErr] = useState("");
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState<SshKey | null>(null);
  const load = useCallback(() => api<{ keys: SshKey[] }>("GET", base).then((r) => setKeys(r.keys), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const remove = async (k: SshKey) => {
    try { await api("DELETE", `${base}/${k.id}`); toast(`Removed ${k.title}`); setRemoving(null); await load(); } catch (e) { setErr(errorText(e)); setRemoving(null); }
  };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">Deploy keys give a server or CI system SSH access to this Repository only. Read-only unless you allow writes.</span>
        <Button variant="pri" onClick={() => setAdding(true)}>Add deploy key</Button>
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {keys && keys.length === 0 && <EmptyState title="No deploy keys" hint="Add a public key to let a machine clone this Repository over SSH." />}
      {keys && keys.length > 0 && (
        <table className="t t-actions">
          <thead><tr><th>Title</th><th>Fingerprint</th><th>Access</th><th>Last used</th><th /></tr></thead>
          <tbody>{keys.map((k) => (
            <tr key={k.id}><td>{k.title}</td><td><code>{k.fingerprint}</code></td>
              <td><Chip tone={k.read_only ? undefined : "bronze"}>{k.read_only ? "read-only" : "read/write"}</Chip></td><td>{when(k.last_used_at)}</td>
              <td><Button onClick={() => setRemoving(k)} aria-label={`Remove ${k.title}`}>Remove</Button></td></tr>
          ))}</tbody>
        </table>
      )}
      <AddSshKeyDialog open={adding} path={base} deploy onClose={() => setAdding(false)} onAdded={() => { setAdding(false); toast("Deploy key added"); void load(); }} />
      <RemoveSshKeyDialog sshKey={removing} onClose={() => setRemoving(null)} onConfirm={remove} />
    </div>
  );
}
