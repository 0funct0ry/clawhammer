import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Token } from "../lib/repos";
import { NewTokenDialog } from "./NewTokenDialog";
import { RevokeTokenDialog } from "./RevokeTokenDialog";
import { TokenSecretDialog } from "./TokenSecretDialog";
import { UseWithAgentDialog } from "./UseWithAgentDialog";
import { useMeta } from "../lib/useFetch";

const when = (s: string | null) => (s ? new Date(s).toLocaleDateString() : "never");

/** Settings › Tokens: lists the signed-in user's Personal Access Tokens (prefix, scopes, last used), creates new ones (secret revealed once) and revokes them after confirmation. */
export function TokensPanel() {
  const [tokens, setTokens] = useState<Token[] | null>(null);
  const [err, setErr] = useState("");
  const [creating, setCreating] = useState(false);
  const [secret, setSecret] = useState<string | null>(null);
  const [revoking, setRevoking] = useState<Token | null>(null);
  const [agent, setAgent] = useState(false);
  const meta = useMeta().data;
  const load = useCallback(() => api<{ tokens: Token[] }>("GET", "/user/tokens").then((r) => setTokens(r.tokens), (e) => setErr(errorText(e))), []);
  useEffect(() => { void load(); }, [load]);
  const revoke = async (t: Token) => {
    try { await api("DELETE", `/user/tokens/${t.id}`); toast(`Revoked ${t.name}`); setRevoking(null); await load(); } catch (e) { setErr(errorText(e)); setRevoking(null); }
  };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">Use a token as the password for Git over HTTP or as a Bearer token for the API and CLI.</span>
        <span className="row" style={{ gap: 6 }}>
          {meta?.mcp?.enabled && <Button onClick={() => setAgent(true)}>Use with an agent</Button>}
          <Button variant="pri" onClick={() => setCreating(true)}>New token</Button>
        </span>
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {tokens && tokens.length === 0 && <EmptyState title="No tokens yet" hint="Create a token to push over HTTP or call the API." />}
      {tokens && tokens.length > 0 && (
        <table className="t t-actions">
          <thead><tr><th>Name</th><th>Token</th><th>Scopes</th><th>Last used</th><th /></tr></thead>
          <tbody>{tokens.map((t) => (
            <tr key={t.id}><td>{t.name}</td><td><code>{t.prefix}…</code></td><td>{t.scopes.join(", ")}</td><td>{when(t.last_used_at)}</td>
              <td><Button onClick={() => setRevoking(t)} aria-label={`Revoke ${t.name}`}>Revoke</Button></td></tr>
          ))}</tbody>
        </table>
      )}
      <NewTokenDialog open={creating} onClose={() => setCreating(false)} onCreated={(_, s) => { setCreating(false); setSecret(s); void load(); }} />
      <UseWithAgentDialog open={agent} onClose={() => setAgent(false)} serverUrl={window.location.origin} path={meta?.mcp?.path} onCreated={() => void load()} />
      <TokenSecretDialog secret={secret} onClose={() => setSecret(null)} />
      <RevokeTokenDialog token={revoking} onClose={() => setRevoking(null)} onConfirm={revoke} />
    </div>
  );
}
