import { useState } from "react";
import { Avatar } from "../components/Avatar";
import { Input } from "../components/ui/Input";
import { Select } from "../components/ui/Select";
import { OrgHeader } from "../parts/OrgHeader";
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
  const [q, setQ] = useState("");
  const [sort, setSort] = useState("name");
  const list = (repos.data?.repos ?? []).filter((r) => r.name.toLowerCase().includes(q.toLowerCase()))
    .sort((a, b) => (sort === "updated" ? (b.pushed_at ?? "").localeCompare(a.pushed_at ?? "") : a.name.localeCompare(b.name)));
  return (
    <div className="page">
      <OrgHeader info={info} tab="repositories" />
      <div className="grid2">
        <Box title="Repositories" right={list.length}>
          <div className="flex flex-wrap items-center gap-2 p-3">
            <Input aria-label="Search repositories" placeholder="Search repositories…" value={q} onChange={(e) => setQ(e.target.value)} className="max-w-60" />
            <Select label="Sort" value={sort} onChange={setSort} options={[{ value: "name", label: "Name" }, { value: "updated", label: "Recently pushed" }]} />
            {info.can_create_repo && <Link to={`/new/repo?owner=${encodeURIComponent(o.slug)}`} className="ml-auto">New Repository</Link>}
          </div>
          {list.length === 0
            ? <EmptyState title="No Repositories yet" hint={info.can_create_repo ? "Use New Repository and pick this Organization as owner." : "There are no Repositories you can see."} />
            : <div className="list">{list.map((r) => <RepoRow key={r.id} repo={r} />)}</div>}
        </Box>
        <aside className="side">
          {info.role && <section><h5>Teams</h5>
            {(teams.data?.teams ?? []).map((t) => <div key={t.id}><Link to={`/${o.slug}/-/teams/${t.slug}`}>{t.name}</Link></div>)}
            {teams.data && teams.data.teams.length === 0 && <p className="hint">No Teams yet.{info.can_manage && <> <Link to={`/${o.slug}/-/teams`}>Create one</Link>.</>}</p>}
          </section>}
          {info.role && <section><h5>Members</h5><div className="row" style={{ flexWrap: "wrap" }}>{(members.data?.members ?? []).map((m) => <Link key={m.id} to={`/${m.username}`} aria-label={m.username}><Avatar who={m.username} name={m.display_name} /></Link>)}</div></section>}
        </aside>
      </div>
    </div>
  );
}
