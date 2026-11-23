import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { AddGpgKeyDialog } from "./AddGpgKeyDialog";

interface GpgKey { id: string; key_id: string; emails: string[]; created_at: string }

/** Settings › GPG keys: lists the signed-in user's OpenPGP keys (key id, emails), adds new ones through a dialog and removes them. */
export function GpgKeysPanel() {
  const [keys, setKeys] = useState<GpgKey[] | null>(null);
  const [err, setErr] = useState("");
  const [adding, setAdding] = useState(false);
  const load = useCallback(() => api<{ keys: GpgKey[] }>("GET", "/user/gpg_keys").then((r) => setKeys(r.keys), (e) => setErr(errorText(e))), []);
  useEffect(() => { void load(); }, [load]);
  const remove = async (k: GpgKey) => {
    try { await api("DELETE", `/user/gpg_keys/${k.id}`); toast(`Removed ${k.key_id}`); await load(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">Commits signed with these keys show as Verified when the committer email is yours.</span>
        <Button variant="pri" onClick={() => setAdding(true)}>Add GPG key</Button>
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {keys && keys.length === 0 && <EmptyState title="No GPG keys yet" hint="Add a public key to get Verified badges on your commits." />}
      {keys && keys.length > 0 && (
        <table className="t t-actions">
          <thead><tr><th>Key ID</th><th>Emails</th><th /></tr></thead>
          <tbody>{keys.map((k) => (
            <tr key={k.id}><td><code>{k.key_id}</code></td><td>{(k.emails ?? []).join(", ")}</td>
              <td><Button onClick={() => remove(k)} aria-label={`Remove ${k.key_id}`}>Remove</Button></td></tr>
          ))}</tbody>
        </table>
      )}
      <AddGpgKeyDialog open={adding} onClose={() => setAdding(false)} onAdded={() => { setAdding(false); toast("GPG key added"); void load(); }} />
    </div>
  );
}
