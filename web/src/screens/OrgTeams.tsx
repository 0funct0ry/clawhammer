import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { RolePicker } from "../components/RolePicker";
import { toast } from "../components/toastBus";
import { Card } from "../components/ui/Card";
import { Dialog } from "../components/ui/Dialog";
import { Input } from "../components/ui/Input";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { OrgInfo, Role, Team } from "../lib/orgs";
import { useApiGet } from "../lib/useApiGet";
import { OrgHeader } from "../parts/OrgHeader";
import { Link } from "../router/Link";
import { NotFound } from "./NotFound";

/** `/{org}/-/teams`: a card grid of Teams, each linking to its page. Owners get New Team (name and default role) in a dialog. */
export function OrgTeams({ org }: { org: string }) {
  const info = useApiGet<OrgInfo>(`/orgs/${org}`);
  const base = `/orgs/${org}/teams`;
  const [teams, setTeams] = useState<Team[] | null>(null);
  const [open, setOpen] = useState(false);
  const [slug, setSlug] = useState("");
  const [role, setRole] = useState<Role>("read");
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ teams: Team[] }>("GET", base).then((r) => setTeams(r.teams), (e) => setErr(errorText(e))), [base]);
  useEffect(() => { void load(); }, [load]);
  if (info.loading) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  if (!info.data) return <NotFound />;
  const create = async () => {
    setErr("");
    try { await api("POST", base, { slug, name: slug, default_role: role }); toast(`Created Team ${slug}`); setSlug(""); setOpen(false); await load(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <div className="page">
      <OrgHeader info={info.data} tab="teams" />
      <div className="mb-3 flex items-center justify-between"><h2 className="text-sm">Teams</h2>{info.data.can_manage && <Button variant="pri" onClick={() => setOpen(true)}>New Team</Button>}</div>
      <FormError message={err} />
      {teams && teams.length === 0 && <EmptyState title="No Teams yet" hint="Teams group members so you can grant them a role on Repositories." />}
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {(teams ?? []).map((t) => (
          <Card key={t.id} className="p-4"><Link to={`/${org}/-/teams/${t.slug}`} className="font-medium">{t.name}</Link><div className="mt-1.5"><Chip>{t.default_role}</Chip></div></Card>
        ))}
      </div>
      <Dialog open={open} title="New Team" onClose={() => setOpen(false)}
        footer={<><Button onClick={() => setOpen(false)}>Cancel</Button><Button variant="pri" disabled={!slug} onClick={create}>Create Team</Button></>}>
        <div className="flex flex-col gap-3">
          <Input aria-label="Team name" value={slug} onChange={(e) => setSlug(e.target.value.toLowerCase())} placeholder="backend" />
          <RolePicker value={role} onChange={setRole} label="Default role" />
        </div>
      </Dialog>
    </div>
  );
}
