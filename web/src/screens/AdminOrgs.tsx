import { Box } from "../components/Box";
import { EmptyState } from "../components/EmptyState";
import { Table } from "../components/Table";
import { useApiGet } from "../lib/useApiGet";
import { useClientTable } from "../lib/useClientTable";
import { Link } from "../router/Link";
import { AdminPager, AdminToolbar } from "./AdminToolbar";

type Org = { slug: string; display_name: string; members: number; created_at: string };

/** Admin › Organizations: every Organization with member count and creation date, searchable, sortable and paginated (GET /admin/orgs). */
export function AdminOrgs() {
  const r = useApiGet<{ orgs: Org[] }>("/admin/orgs");
  const t = useClientTable<Org>(r.data?.orgs ?? [], (o) => `${o.slug} ${o.display_name}`, { name: (a, b) => a.slug.localeCompare(b.slug), members: (a, b) => b.members - a.members, newest: (a, b) => b.created_at.localeCompare(a.created_at) });
  return (
    <Box title="Organizations" right={r.data?.orgs.length}>
      <AdminToolbar label="Search organizations" q={t.q} onQ={t.setQ} sort={t.sort} onSort={t.setSort} sorts={[{ value: "name", label: "Name" }, { value: "members", label: "Most members" }, { value: "newest", label: "Newest" }]} />
      {r.data && t.total === 0 ? <EmptyState title="No Organizations" hint="Organizations created by users are listed here." /> : (
        <Table rows={t.rows} columns={[
          { key: "o", header: "Organization", render: (o) => <><Link to={`/${o.slug}`}>{o.display_name || o.slug}</Link> <span className="hint">{o.slug}</span></> },
          { key: "m", header: "Members", render: (o) => o.members },
          { key: "c", header: "Created", render: (o) => new Date(o.created_at).toLocaleDateString() },
        ]} />)}
      <AdminPager page={t.page} pageCount={t.pageCount} onChange={t.setPage} />
    </Box>
  );
}
