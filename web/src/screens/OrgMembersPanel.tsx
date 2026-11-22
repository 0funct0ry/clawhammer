import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { FormError } from "../components/FormError";
import { UserPicker } from "../components/UserPicker";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { OrgMember } from "../lib/orgs";
import { Link } from "../router/Link";

/** Organization settings › Members. Props: `org` slug. Lists members with role chips; owners can add a User by username, promote or demote, and remove. The server refuses removing the last owner and the panel shows why. */
export function OrgMembersPanel({ org }: { org: string }) {
  const base = `/orgs/${org}/members`;
  const [members, setMembers] = useState<OrgMember[]>([]);
  const [user, setUser] = useState("");
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ members: OrgMember[] }>("GET", base).then((r) => setMembers(r.members), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const act = async (fn: () => Promise<unknown>, done: string) => {
    setErr("");
    try { await fn(); toast(done); await load(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", gap: 8 }}>
        <UserPicker label="Username" value={user} onChange={setUser} exclude={members.map((m) => m.username)} />
        <Button variant="pri" disabled={!user} onClick={() => act(async () => { await api("PUT", `${base}/${user}`, { role: "member" }); setUser(""); }, `Added ${user}`)}>Add member</Button>
      </div>
      <div style={{ padding: "0 14px" }}><FormError message={err} /></div>
      <table className="t t-actions">
        <thead><tr><th>Member</th><th>Role</th><th /></tr></thead>
        <tbody>{members.map((m) => (
          <tr key={m.id}>
            <td><Link to={`/${m.username}`}>{m.username}</Link> <span className="hint">{m.display_name}</span></td>
            <td><Chip tone={m.role === "owner" ? "bronze" : undefined}>{m.role}</Chip></td>
            <td>
              <Button sm onClick={() => act(() => api("PUT", `${base}/${m.username}`, { role: m.role === "owner" ? "member" : "owner" }), `Updated ${m.username}`)}>{m.role === "owner" ? "Make member" : "Make owner"}</Button>{" "}
              <Button sm aria-label={`Remove ${m.username}`} onClick={() => act(() => api("DELETE", `${base}/${m.username}`), `Removed ${m.username}`)}>Remove</Button>
            </td>
          </tr>
        ))}</tbody>
      </table>
    </div>
  );
}
