import { useCallback, useEffect, useState } from "react";
import { AdminDeletedRepos } from "../components/AdminDeletedRepos";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { Table } from "../components/Table";
import { toast } from "../components/toastBus";
import { Dialog } from "../components/ui/Dialog";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { Link } from "../router/Link";
import { fmtBytes } from "./AdminDashboard";
import { AdminPager, AdminToolbar } from "./AdminToolbar";

type Row = { owner: string; name: string; visibility: string; size_bytes: number; created_at: string };

/**
 * Admin › Repositories: every Repository with owner, visibility and size on disk, searched, sorted and paginated by the server
 * (GET /admin/repos). Delete (a soft delete) asks you to type owner/name first; deleted Repositories are listed below for restoring.
 */
export function AdminRepos() {
  const [q, setQ] = useState("");
  const [sort, setSort] = useState("created");
  const [page, setPage] = useState(1);
  const [data, setData] = useState<{ repos: Row[]; total: number; per: number } | null>(null);
  const [del, setDel] = useState<Row | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ repos: Row[]; total: number; per: number }>("GET", `/admin/repos?q=${encodeURIComponent(q)}&sort=${sort}&page=${page}`).then(setData, (e) => setErr(errorText(e))), [q, sort, page]);
  useEffect(() => { const id = setTimeout(() => void load(), 200); return () => clearTimeout(id); }, [load]);
  const pages = data ? Math.max(1, Math.ceil(data.total / data.per)) : 1;
  return (
    <>
    <Box title="Repositories" right={data?.total}>
      <AdminToolbar label="Search repositories" q={q} onQ={(v) => { setQ(v); setPage(1); }} sort={sort} onSort={(v) => { setSort(v); setPage(1); }} sorts={[{ value: "created", label: "Newest" }, { value: "name", label: "Name" }, { value: "size", label: "Largest" }]} />
      <div className="px-3"><FormError message={err} /></div>
      {data && data.repos.length === 0 ? <EmptyState title="No Repositories" hint="Repositories created on this instance are listed here." /> : data && (
        <Table rows={data.repos} columns={[
          { key: "r", header: "Repository", render: (r) => <Link to={`/${r.owner}/${r.name}`}>{r.owner}/{r.name}</Link> },
          { key: "v", header: "Visibility", render: (r) => <Chip>{r.visibility}</Chip> },
          { key: "s", header: "Size", render: (r) => fmtBytes(r.size_bytes) },
          { key: "d", header: "", render: (r) => <Button sm aria-label={`Delete ${r.owner}/${r.name}`} onClick={() => setDel(r)}>Delete</Button> },
        ]} />)}
      <AdminPager page={page} pageCount={pages} onChange={setPage} />
      {del && <Dialog open title="Delete Repository" description="The Repository disappears at once and can be restored for 7 days; then it and its Git data are purged." confirmName={`${del.owner}/${del.name}`} onClose={() => setDel(null)}
        onConfirm={() => { api("DELETE", `/admin/repos/${del.owner}/${del.name}`).then(() => { toast("Repository deleted"); setDel(null); return load(); }, (e) => { setErr(errorText(e)); setDel(null); }); }} />}
    </Box>
    <div className="mt-4"><AdminDeletedRepos /></div>
    </>
  );
}
