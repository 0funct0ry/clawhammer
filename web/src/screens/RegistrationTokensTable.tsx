import { Button } from "../components/Button";
import { Badge } from "../components/ui/Badge";
import type { RegTokenJson } from "../lib/runners";

/** Registration tokens of a scope: status (active, used, expired), expiry and Revoke for unused ones. Secrets are never listed. */
export function RegistrationTokensTable({ tokens, onRevoke }: { tokens: RegTokenJson[]; onRevoke: (t: RegTokenJson) => void }) {
  if (tokens.length === 0) return null;
  const tone = { active: "success", used: "secondary", expired: "outline" } as const;
  return (
    <div>
      <h4 className="m-0 px-3.5 pt-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Registration tokens</h4>
      <table className="t t-actions" aria-label="Registration tokens">
        <thead><tr><th>Status</th><th>Created</th><th>Expires</th><th /></tr></thead>
        <tbody>{tokens.map((t) => (
          <tr key={t.id}>
            <td><Badge variant={tone[t.status]}>{t.status}</Badge></td>
            <td>{new Date(t.created_at).toLocaleString()}</td>
            <td>{new Date(t.expires_at).toLocaleString()}</td>
            <td>{t.status === "active" && <Button onClick={() => onRevoke(t)} aria-label="Revoke token">Revoke</Button>}</td>
          </tr>
        ))}</tbody>
      </table>
    </div>
  );
}
