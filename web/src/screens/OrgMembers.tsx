import { useCallback, useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { FormError } from "../components/FormError";
import { UserPicker } from "../components/UserPicker";
import { toast } from "../components/toastBus";
import { Dialog } from "../components/ui/Dialog";
import { Input } from "../components/ui/Input";
import { Segmented } from "../components/ui/Segmented";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { OrgInfo, OrgMember } from "../lib/orgs";
import { useApiGet } from "../lib/useApiGet";
import { OrgHeader } from "../parts/OrgHeader";
import { Link } from "../router/Link";
import { NotFound } from "./NotFound";

/**
 * `/{org}/-/members`: Organization members with search and a role filter. Owners get an Invite dialog (adds an existing user
 * as member or owner) and per-row role change and remove; the server refuses removing the last owner and the page shows why.
 */
export function OrgMembers({ org }: { org: string }) {
  const info = useApiGet<OrgInfo>(`/orgs/${org}`);
  const base = `/orgs/${org}/members`;
  const [members, setMembers] = useState<OrgMember[]>([]);
  const [q, setQ] = useState("");
  const [role, setRole] = useState("all");
  const [open, setOpen] = useState(false);
  const [user, setUser] = useState("");
  const [invRole, setInvRole] = useState("member");
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ members: OrgMember[] }>("GET", base).then((r) => setMembers(r.members), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const act = async (fn: () => Promise<unknown>, done: string) => { setErr(""); try { await fn(); toast(done); await load(); } catch (e) { setErr(errorText(e)); } };
  if (info.loading) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (!info.data) return <NotFound />;
  const manage = info.data.can_manage;
  const shown = members.filter((m) => (role === "all" || m.role === role) && `${m.username} ${m.display_name}`.toLowerCase().includes(q.toLowerCase()));
  return (
    <div className="page">
      <OrgHeader info={info.data} tab="members" />
      <FormError message={err} />
      <Box title="Members" right={members.length}>
        <div className="flex flex-wrap items-center gap-2 p-3">
          <Input aria-label="Search members" placeholder="Search members…" value={q} onChange={(e) => setQ(e.target.value)} className="max-w-60" />
          <Segmented label="Role" value={role} onChange={setRole} options={[{ value: "all", label: "All" }, { value: "owner", label: "Owners" }, { value: "member", label: "Members" }]} />
          {manage && <Button variant="pri" className="ml-auto" onClick={() => setOpen(true)}>Invite</Button>}
        </div>
        <table className="t t-actions">
          <thead><tr><th>Member</th><th>Role</th>{manage && <th />}</tr></thead>
          <tbody>{shown.map((m) => (
            <tr key={m.id}>
              <td><Link to={`/${m.username}`}>{m.username}</Link> <span className="hint">{m.display_name}</span></td>
              <td><Chip tone={m.role === "owner" ? "bronze" : undefined}>{m.role}</Chip></td>
              {manage && <td>
                <Button sm onClick={() => act(() => api("PUT", `${base}/${m.username}`, { role: m.role === "owner" ? "member" : "owner" }), `Updated ${m.username}`)}>{m.role === "owner" ? "Make member" : "Make owner"}</Button>{" "}
                <Button sm aria-label={`Remove ${m.username}`} onClick={() => act(() => api("DELETE", `${base}/${m.username}`), `Removed ${m.username}`)}>Remove</Button>
              </td>}
            </tr>
          ))}</tbody>
        </table>
      </Box>
      <Dialog open={open} title="Invite to organization" description="Add an existing user to this Organization." onClose={() => setOpen(false)}
        footer={<><Button onClick={() => setOpen(false)}>Cancel</Button>
          <Button variant="pri" disabled={!user} onClick={() => act(async () => { await api("PUT", `${base}/${user}`, { role: invRole }); setUser(""); setOpen(false); }, `Added ${user}`)}>Invite</Button></>}>
        <div className="flex flex-col gap-3">
          <UserPicker label="Username" value={user} onChange={setUser} exclude={members.map((m) => m.username)} />
          <Segmented label="Invite role" value={invRole} onChange={setInvRole} options={[{ value: "member", label: "Member" }, { value: "owner", label: "Owner" }]} />
        </div>
      </Dialog>
    </div>
  );
}
