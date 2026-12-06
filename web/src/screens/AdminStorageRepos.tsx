import { Table } from "../components/Table";
import { useApiGet } from "../lib/useApiGet";
import { fmtBytes } from "./AdminDashboard";

type Row = { owner: string; name: string; visibility: string; size_bytes: number };

/** Admin › Storage: the ten largest Repositories on disk (GET /admin/repos?sort=size), each linking to its Repository. Renders nothing while loading and a one-line note when there are none. */
export function AdminStorageRepos() {
  const r = useApiGet<{ repos: Row[]; total: number }>("/admin/repos?sort=size&per=10");
  if (!r.data) return null;
  if (r.data.repos.length === 0) return <p className="p-3 text-[13px] text-muted-foreground">No Repositories yet.</p>;
  return (
    <Table rows={r.data.repos} columns={[
      { key: "n", header: "Largest Repositories", render: (x) => <a href={`/${x.owner}/${x.name}`}>{x.owner}/{x.name}</a> },
      { key: "v", header: "Visibility", render: (x) => x.visibility },
      { key: "s", header: "Size", render: (x) => fmtBytes(x.size_bytes) },
    ]} />
  );
}
