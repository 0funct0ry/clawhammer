import { useState } from "react";
import { Avatar } from "../components/Avatar";
import { Badge } from "../components/ui/Badge";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { CardAction } from "../components/ui/CardAction";
import { CardContent } from "../components/ui/CardContent";
import { CardHeader } from "../components/ui/CardHeader";
import { CardTitle } from "../components/ui/CardTitle";
import { Icon } from "../icons/Icon";
import { ago } from "../lib/browse";
import { useNavigate } from "../router/hooks";
import { Input } from "../components/ui/Input";
import { Select } from "../components/ui/Select";
import { OrgHeader } from "../parts/OrgHeader";
import { EmptyState } from "../components/EmptyState";
import { useApiGet } from "../lib/useApiGet";
import type { OrgInfo, OrgMember, Team } from "../lib/orgs";
import type { Repo } from "../lib/repos";
import { Link } from "../router/Link";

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
  const navigate = useNavigate();
  const [q, setQ] = useState("");
  const [sort, setSort] = useState("name");
  const list = (repos.data?.repos ?? []).filter((r) => r.name.toLowerCase().includes(q.toLowerCase()))
    .sort((a, b) => (sort === "updated" ? (b.pushed_at ?? "").localeCompare(a.pushed_at ?? "") : a.name.localeCompare(b.name)));
  return (
    <div className="page">
      <OrgHeader info={info} tab="repositories" />
      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_300px]">
        <div>
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <div className="relative min-w-48 flex-1"><Icon name="search" size={14} className="absolute left-2.5 top-2.5 text-subtle" /><Input aria-label="Search repositories" placeholder="Find a repository…" value={q} onChange={(e) => setQ(e.target.value)} className="pl-8" /></div>
            <Select label="Sort" value={sort} onChange={setSort} options={[{ value: "name", label: "Name" }, { value: "updated", label: "Recently pushed" }]} />
            {info.can_create_repo && <Button size="sm" onClick={() => navigate(`/new/repo?owner=${encodeURIComponent(o.slug)}`)}><Icon name="plus" size={14} />New Repository</Button>}
          </div>
          <Card>
            {list.length === 0
              ? <EmptyState title="No Repositories yet" hint={info.can_create_repo ? "Use New Repository and pick this Organization as owner." : "There are no Repositories you can see."} />
              : list.map((r) => (
                <div key={r.id} className="border-t border-border-subtle p-4 first:border-t-0">
                  <div className="flex items-center gap-2"><Link to={`/${r.owner}/${r.name}`} className="text-[15px] font-bold">{r.name}</Link><Badge variant="outline">{r.visibility}</Badge></div>
                  {r.description && <p className="m-0 mt-1 text-muted-foreground">{r.description}</p>}
                  <p className="m-0 mt-2 text-xs text-muted-foreground">{r.pushed_at ? `Updated ${ago(r.pushed_at)}` : "Empty"}</p>
                </div>
              ))}
          </Card>
        </div>
        <aside className="grid gap-4">
          {o.description && <Card><CardHeader><CardTitle>About</CardTitle></CardHeader><CardContent><p className="m-0 text-muted-foreground">{o.description}</p></CardContent></Card>}
          {info.role && (
            <Card><CardHeader><CardTitle>Members</CardTitle><CardAction><Link to={`/${o.slug}/-/members`} className="text-xs">View all</Link></CardAction></CardHeader>
              <CardContent><div className="flex flex-wrap gap-1.5">{(members.data?.members ?? []).map((m) => <Link key={m.id} to={`/${m.username}`} aria-label={m.username}><Avatar who={m.username} name={m.display_name} /></Link>)}</div></CardContent></Card>
          )}
          {info.role && (
            <Card><CardHeader><CardTitle>Teams</CardTitle><CardAction><Link to={`/${o.slug}/-/teams`} className="text-xs">View all</Link></CardAction></CardHeader>
              <div>
                {(teams.data?.teams ?? []).map((t) => <Link key={t.id} to={`/${o.slug}/-/teams/${t.slug}`} className="flex items-center gap-2.5 border-t border-border-subtle px-4 py-2.5 font-bold text-foreground first:border-t-0 hover:bg-accent">{t.name}</Link>)}
                {teams.data && teams.data.teams.length === 0 && <p className="m-0 px-4 py-3 text-muted-foreground">No Teams yet.{info.can_manage && <> <Link to={`/${o.slug}/-/teams`}>Create one</Link>.</>}</p>}
              </div>
            </Card>
          )}
        </aside>
      </div>
    </div>
  );
}
