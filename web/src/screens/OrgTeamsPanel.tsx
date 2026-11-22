import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { Input } from "../components/Input";
import { RolePicker } from "../components/RolePicker";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { Role, Team } from "../lib/orgs";
import { Link } from "../router/Link";

/** Organization settings › Teams. Props: `org` slug. Lists Teams (linking to their pages) and lets owners create one with a default Repository role or delete one. */
export function OrgTeamsPanel({ org }: { org: string }) {
  const base = `/orgs/${org}/teams`;
  const [teams, setTeams] = useState<Team[]>([]);
  const [slug, setSlug] = useState("");
  const [role, setRole] = useState<Role>("read");
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ teams: Team[] }>("GET", base).then((r) => setTeams(r.teams), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  const act = async (fn: () => Promise<unknown>, done: string) => {
    setErr("");
    try { await fn(); toast(done); await load(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", gap: 8, flexWrap: "wrap" }}>
        <Input aria-label="Team name" value={slug} onChange={(e) => setSlug(e.target.value.toLowerCase())} placeholder="backend" />
        <RolePicker value={role} onChange={setRole} label="Default role" />
        <Button variant="pri" disabled={!slug} onClick={() => act(async () => { await api("POST", base, { slug, name: slug, default_role: role }); setSlug(""); }, `Created Team ${slug}`)}>Create Team</Button>
      </div>
      <div style={{ padding: "0 14px" }}><FormError message={err} /></div>
      {teams.length === 0 ? <EmptyState title="No Teams yet" hint="Teams group members so you can grant them a role on Repositories." /> : (
        <table className="t t-actions">
          <thead><tr><th>Team</th><th>Default role</th><th /></tr></thead>
          <tbody>{teams.map((t) => (
            <tr key={t.id}><td><Link to={`/${org}/-/teams/${t.slug}`}>{t.name}</Link></td><td><Chip>{t.default_role}</Chip></td>
              <td><Button sm aria-label={`Delete ${t.slug}`} onClick={() => act(() => api("DELETE", `${base}/${t.slug}`), `Deleted ${t.slug}`)}>Delete</Button></td></tr>
          ))}</tbody>
        </table>
      )}
    </div>
  );
}
