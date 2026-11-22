import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { StatusIcon } from "../components/StatusIcon";
import { Who } from "../components/Who";
import { useShowAgents } from "../lib/agentFeatures";
import { Link } from "../router/Link";
import { ORG, REPOS, TEAMS, person } from "../mock/data";
import { UserProfile } from "./UserProfile";

/** `/{owner}`: a real User profile (see UserProfile), or the still-mock Organization page with Repositories, Teams, members and Agents* until Organizations land (M6). */
export function OwnerPage({ owner }: { owner: string }) {
  const [agents] = useShowAgents();
  const isOrg = owner === ORG;
  if (!isOrg) return <UserProfile username={owner} />;
  const u = person(owner);
  return (
    <div className="page">
      <div className="row" style={{ gap: 12 }}>
        {isOrg ? <span className="av" style={{ width: 40, height: 40, borderRadius: 8, background: "var(--blue)", fontSize: 16 }}>N</span> : <Avatar who={owner} size={40} />}
        <div><h1 className="h1">{isOrg ? "northwind" : u?.name ?? owner}</h1><p className="sub">{isOrg ? "Organization, 5 Repositories, 5 members" : `@${owner}`}</p></div>
      </div>
      <div className="grid2" style={{ marginTop: 18 }}>
        <Box title="Repositories" right={REPOS.length}><div className="list">
          {REPOS.map((r) => <Link key={r.n} to={`/${ORG}/${r.n}`} data-row=""><StatusIcon s={r.st} /><div style={{ minWidth: 0 }}><div className="t">{r.n} <Chip>{r.vis}</Chip></div><div className="m">{r.d}</div></div><span className="end">{r.lang}, {r.up}</span></Link>)}
        </div></Box>
        <aside className="side">
          {isOrg && <section><h5>Teams</h5>{TEAMS.map((t) => <div key={t}>{t}</div>)}</section>}
          {isOrg && <section><h5>Members</h5><div className="row" style={{ flexWrap: "wrap" }}>{["daniel", "sarah", "tom", "emily", "james"].map((m) => <Link key={m} to={`/${m}`}><Avatar who={m} /></Link>)}</div></section>}
          {agents && <section><h5>Agents</h5>{["scout", "fixer", "warden"].filter((a) => isOrg || person(a)?.sponsor === owner).map((a) => <div key={a} style={{ marginBottom: 4 }}><Link to={`/${ORG}/-/agents/${a}`}><Who k={a} /></Link></div>)}</section>}
        </aside>
      </div>
    </div>
  );
}
