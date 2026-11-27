import { useCallback, useEffect, useState } from "react";
import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { FormError } from "../components/FormError";
import { UserPicker } from "../components/UserPicker";
import { toast } from "../components/toastBus";
import { api, ApiError } from "../lib/api";
import { errorText } from "../lib/errorText";
import type { OrgInfo, OrgMember, Team } from "../lib/orgs";
import { useApiGet } from "../lib/useApiGet";
import { OrgHeader } from "../parts/OrgHeader";
import { useNavigate } from "../router/hooks";
import { Link } from "../router/Link";
import { useUser } from "../lib/session";
import { NotFound } from "./NotFound";

/** `/{org}/-/teams/{team}`: a Team's members and default role. Members of the Organization can see it; owners can add or remove members. Non-members get the 404 page. */
export function TeamPage({ org, team }: { org: string; team: string }) {
  const base = `/orgs/${org}/teams/${team}`;
  const navigate = useNavigate();
  const me = useUser();
  const info = useApiGet<OrgInfo>(`/orgs/${org}`);
  const [data, setData] = useState<{ team: Team; members: OrgMember[] } | null>(null);
  const [missing, setMissing] = useState(false);
  const [user, setUser] = useState("");
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ team: Team; members: OrgMember[] }>("GET", base).then(setData, (e) => (e instanceof ApiError && e.status === 404 ? setMissing(true) : setErr(errorText(e)))), [base]);
  useEffect(() => { void load(); }, [load]);
  if (missing) return <NotFound />;
  if (!data) return <div className="page"><p className="sub" role="status">Loading…</p></div>;
  const manage = info.data?.can_manage;
  const act = async (fn: () => Promise<unknown>, done: string) => { setErr(""); try { await fn(); toast(done); await load(); } catch (e) { setErr(errorText(e)); } };
  return (
    <div className="page">
      {info.data && <OrgHeader info={info.data} tab="teams" />}
      <h1 className="h1">{data.team.name} <Chip>{data.team.default_role}</Chip></h1>
      <p className="hint">Team in <Link to={`/${org}`}>{org}</Link></p>
      <FormError message={err} />
      {me && data.members.some((m) => m.username === me.username) && <p><Button sm onClick={() => act(async () => { await api("DELETE", `${base}/members/${me.username}`); navigate(`/${org}/-/teams`); }, `Left ${data.team.name}`)}>Leave Team</Button></p>}
      <Box title="Members" right={data.members.length}>
        {manage && <div className="row" style={{ padding: "10px 14px", gap: 8 }}>
          <UserPicker label="Username" value={user} onChange={setUser} exclude={data.members.map((m) => m.username)} />
          <Button variant="pri" disabled={!user} onClick={() => act(async () => { await api("PUT", `${base}/members/${user}`); setUser(""); }, `Added ${user}`)}>Add to Team</Button>
        </div>}
        <div className="list">{data.members.map((m) => (
          <div key={m.id} className="row" style={{ padding: "8px 14px", gap: 8 }}>
            <Avatar who={m.username} name={m.display_name} /><Link to={`/${m.username}`}>{m.username}</Link>
            {manage && <span style={{ marginLeft: "auto" }}><Button sm aria-label={`Remove ${m.username}`} onClick={() => act(() => api("DELETE", `${base}/members/${m.username}`), `Removed ${m.username}`)}>Remove</Button></span>}
          </div>
        ))}</div>
      </Box>
    </div>
  );
}
