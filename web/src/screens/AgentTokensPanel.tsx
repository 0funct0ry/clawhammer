import { useCallback, useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Token } from "../lib/repos";
import { TokenSecretDialog } from "./TokenSecretDialog";

const when = (s: string | null) => (s ? new Date(s).toLocaleDateString() : "never");

/**
 * Tokens (`cwh_agt_`) of one Agent, for its Sponsor: lists prefix, scopes and last use, creates a
 * token (secret shown once in the reveal dialog) and revokes one. `slug` is the Agent.
 */
export function AgentTokensPanel({ slug }: { slug: string }) {
  const [tokens, setTokens] = useState<Token[] | null>(null);
  const [err, setErr] = useState("");
  const [secret, setSecret] = useState<string | null>(null);
  const load = useCallback(() => api<{ tokens: Token[] }>("GET", `/agents/${slug}/tokens`).then((r) => setTokens(r.tokens), (e) => setErr(errorText(e))), [slug]);
  useEffect(() => { void load(); }, [load]);
  const create = async () => {
    try { const r = await api<{ secret: string }>("POST", `/agents/${slug}/tokens`, { name: `token-${new Date().toISOString().slice(0, 10)}` }); setSecret(r.secret); await load(); } catch (e) { setErr(errorText(e)); }
  };
  const revoke = async (t: Token) => {
    try { await api("DELETE", `/agents/${slug}/tokens/${t.id}`); toast(`Revoked ${t.name}`); await load(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Box title="Agent tokens" right={<Button variant="pri" onClick={create}>New token</Button>}>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {tokens && tokens.length === 0 && <EmptyState title="No tokens" hint="Create a token so the Agent can connect over Git, the API or MCP." />}
      {tokens && tokens.length > 0 && (
        <table className="t t-actions">
          <thead><tr><th>Name</th><th>Token</th><th>Scopes</th><th>Last used</th><th /></tr></thead>
          <tbody>{tokens.map((t) => (
            <tr key={t.id}><td>{t.name}</td><td><code>{t.prefix}…</code></td><td>{t.scopes.join(", ")}</td><td>{when(t.last_used_at)}</td>
              <td><Button onClick={() => revoke(t)} aria-label={`Revoke ${t.name}`}>Revoke</Button></td></tr>
          ))}</tbody>
        </table>
      )}
      <TokenSecretDialog secret={secret} onClose={() => setSecret(null)} />
    </Box>
  );
}
