import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { EmptyState } from "../components/EmptyState";
import { useApiGet } from "../lib/useApiGet";
import type { OrgInfo, OrgMember, Team } from "../lib/orgs";
import type { Repo } from "../lib/repos";
import { Link } from "../router/Link";
import { RepoRow } from "./RepoRow";

/**
 * `/{org}`: an Organization's page. Props: `info` is the GET /owners/{slug} answer. Shows the
 * Repositories you may see, plus Teams and members (members only see these; others get empty
 * lists because the server hides them). Owners get a Settings link.
 */
export function OrgPage({ info }: { info: OrgInfo }) {
  const o = info.org;
  const repos = useApiGet<{ repos: Repo[] }>(`/repos?owner=${encodeURIComponent(o.slug)}`);
  const members = useApiGet<{ members: OrgMember[] }>(info.role ? `/orgs/${o.slug}/members` : null);
  const teams = useApiGet<{ teams: Team[] }>(info.role ? `/orgs/${o.slug}/teams` : null);
  const list = repos.data?.repos ?? [];
  return (
    <div className="page">
      <div className="row" style={{ gap: 12 }}>
        <span className="av" style={{ width: 40, height: 40, borderRadius: 8, background: "var(--primary)", fontSize: 16 }}>{o.slug[0]?.toUpperCase()}</span>
        <div><h1 className="h1">{o.display_name || o.slug}</h1><p className="sub">Organization{o.description ? `, ${o.description}` : ""}</p></div>
        {info.can_manage && <span style={{ marginLeft: "auto" }}><Link to={`/${o.slug}/-/settings`}>Settings</Link></span>}
      </div>
      <div className="grid2" style={{ marginTop: 18 }}>
        <Box title="Repositories" right={list.length}>
          {list.length === 0
            ? <EmptyState title="No Repositories yet" hint={info.can_create_repo ? "Use New Repository in the top bar and pick this Organization as owner." : "There are no Repositories you can see."} />
            : <div className="list">{list.map((r) => <RepoRow key={r.id} repo={r} />)}</div>}
        </Box>
        <aside className="side">
          {info.role && <section><h5>Teams</h5>
            {(teams.data?.teams ?? []).map((t) => <div key={t.id}><Link to={`/${o.slug}/-/teams/${t.slug}`}>{t.name}</Link></div>)}
            {teams.data && teams.data.teams.length === 0 && <p className="hint">No Teams yet.{info.can_manage && <> <Link to={`/${o.slug}/-/settings`}>Create one in Settings</Link>.</>}</p>}
          </section>}
          {info.role && <section><h5>Members</h5><div className="row" style={{ flexWrap: "wrap" }}>{(members.data?.members ?? []).map((m) => <Link key={m.id} to={`/${m.username}`} aria-label={m.username}><Avatar who={m.username} name={m.display_name} /></Link>)}</div></section>}
        </aside>
      </div>
    </div>
  );
}
