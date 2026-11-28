import { useEffect, useState } from "react";
import { PageContainer } from "../components/layout/PageContainer";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";
import { Input } from "../components/ui/Input";
import { Pagination } from "../components/ui/Pagination";
import { Select } from "../components/ui/Select";
import { Tabs } from "../components/ui/Tabs";
import type { ExploreOrg, ExploreRepos, ExploreUser } from "../lib/shell";
import { useApiGet } from "../lib/useApiGet";
import { useNavigate } from "../router/hooks";
import { ExploreOrgRow } from "../parts/ExploreOrgRow";
import { ExploreRepoRow } from "../parts/ExploreRepoRow";
import { ExploreUserRow } from "../parts/ExploreUserRow";

type Kind = "repos" | "users" | "orgs";
const TABS = [{ id: "repos", label: "Repositories" }, { id: "users", label: "Users" }, { id: "orgs", label: "Organizations" }];
const SORTS = [{ value: "updated", label: "Recently updated" }, { value: "newest", label: "Newest" }, { value: "alpha", label: "Alphabetical" }];
const LIMIT = 20;
const PLACEHOLDER: Record<Kind, string> = { repos: "Search repositories…", users: "Search users…", orgs: "Search organizations…" };

/**
 * Explore (`/explore/repos|users|orgs`): underline tabs, search (seeded from `?q=`, e.g. from the palette) and sort, visibility-filtered
 * results from GET /explore/*, paged with the server's offset cursor.
 */
export function Explore({ kind }: { kind: Kind }) {
  const navigate = useNavigate();
  const [text, setText] = useState(() => new URLSearchParams(window.location.search).get("q") ?? "");
  const [q, setQ] = useState(text);
  const [sort, setSort] = useState("updated");
  const [page, setPage] = useState(1);
  useEffect(() => { const t = setTimeout(() => { setQ(text); setPage(1); }, 250); return () => clearTimeout(t); }, [text]);
  useEffect(() => { setPage(1); }, [kind, sort]);
  const cursor = page > 1 ? `&cursor=${(page - 1) * LIMIT}` : "";
  const s = useApiGet<ExploreRepos & { users?: ExploreUser[]; orgs?: ExploreOrg[] }>(`/explore/${kind}?q=${encodeURIComponent(q)}&sort=${sort}&limit=${LIMIT}${cursor}`);
  const rows = kind === "repos" ? s.data?.repos : kind === "users" ? s.data?.users : s.data?.orgs;
  return (
    <PageContainer size="default">
      <h1 className="mb-3 mt-0 text-xl font-bold tracking-tight">Explore</h1>
      <Tabs label="Explore" tabs={TABS} value={kind} onChange={(id) => navigate(`/explore/${id}`)} />
      <div className="my-3 flex flex-wrap items-center gap-2">
        <Input className="min-w-40 flex-1" aria-label={PLACEHOLDER[kind]} placeholder={PLACEHOLDER[kind]} value={text} onChange={(e) => setText(e.target.value)} />
        <Select label="Sort" options={SORTS} value={sort} onChange={setSort} className="w-44" />
      </div>
      <Card>
        {s.loading && <p role="status" className="m-0 p-3 text-muted-foreground">Loading…</p>}
        {s.error && <p role="alert" className="m-0 p-3 text-destructive">{s.error.message}</p>}
        {rows && rows.length === 0 && <EmptyState icon="explore" title="Nothing found" description={q ? "Try a different search." : "Nothing is visible to you here yet."} />}
        <ul className="m-0 list-none p-0">
          {kind === "repos" && s.data?.repos?.map((r) => <ExploreRepoRow key={r.id} repo={r} />)}
          {kind === "users" && s.data?.users?.map((u) => <ExploreUserRow key={u.username} user={u} />)}
          {kind === "orgs" && s.data?.orgs?.map((o) => <ExploreOrgRow key={o.slug} org={o} />)}
        </ul>
        {(page > 1 || s.data?.next_cursor) && <Pagination page={page} pageCount={s.data?.next_cursor ? page + 1 : page} onChange={setPage} />}
      </Card>
    </PageContainer>
  );
}
