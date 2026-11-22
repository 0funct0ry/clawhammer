import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { UserPicker } from "../components/UserPicker";
import { RolePicker } from "../components/RolePicker";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Grant, Role } from "../lib/orgs";

/**
 * Repository settings › Access: direct collaborators and (for Organization Repositories) Team
 * grants. Props: `owner`, `repo`, and `orgOwned` to offer the Team form. Admin only; the server's
 * refusal is shown for everyone else.
 */
export function CollaboratorsPanel({ owner, repo, orgOwned }: { owner: string; repo: string; orgOwned: boolean }) {
  const base = `/repos/${owner}/${repo}`;
  const [grants, setGrants] = useState<Grant[] | null>(null);
  const [user, setUser] = useState("");
  const [team, setTeam] = useState("");
  const [role, setRole] = useState<Role>("read");
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ grants: Grant[] }>("GET", `${base}/access`).then((r) => setGrants(r.grants), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const act = async (fn: () => Promise<unknown>, done: string) => { setErr(""); try { await fn(); toast(done); await load(); } catch (e) { setErr(errorText(e)); } };
  const path = (g: Grant) => `${base}/${g.subject_kind === "team" ? "teams" : "collaborators"}/${g.slug}`;
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", gap: 8, flexWrap: "wrap" }}>
        <UserPicker label="Username" value={user} onChange={setUser} exclude={(grants ?? []).filter((g) => g.subject_kind === "principal").map((g) => g.slug)} />
        <Button variant="pri" disabled={!user} onClick={() => act(async () => { await api("PUT", `${base}/collaborators/${user}`, { role }); setUser(""); }, `Added ${user}`)}>Add collaborator</Button>
        {orgOwned && <><Input aria-label="Team" value={team} onChange={(e) => setTeam(e.target.value)} placeholder="team" />
          <Button disabled={!team} onClick={() => act(async () => { await api("PUT", `${base}/teams/${team}`, { role }); setTeam(""); }, `Granted ${team}`)}>Grant Team</Button></>}
        <RolePicker value={role} onChange={setRole} label="Role to grant" />
      </div>
      <div style={{ padding: "0 14px" }}><FormError message={err} /></div>
      {grants && grants.length === 0 && <EmptyState title="No direct grants" hint="Only owners and people with a grant can write to this Repository." />}
      {grants && grants.length > 0 && (
        <table className="t t-actions">
          <thead><tr><th>Who</th><th>Role</th><th /></tr></thead>
          <tbody>{grants.map((g) => (
            <tr key={g.subject_kind + g.subject_id}><td>{g.subject_kind === "team" ? `Team ${g.slug}` : g.slug}</td><td><Chip>{g.role}</Chip></td>
              <td><Button sm aria-label={`Remove ${g.slug}`} onClick={() => act(() => api("DELETE", path(g)), `Removed ${g.slug}`)}>Remove</Button></td></tr>
          ))}</tbody>
        </table>
      )}
    </div>
  );
}
