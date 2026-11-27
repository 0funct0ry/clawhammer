import { Box } from "../components/Box";
import { useApiGet } from "../lib/useApiGet";
import { fmtBytes } from "./AdminDashboard";

/** Admin › Storage: how much disk the Repositories use and how many directories on disk no Repository points at (cleared by the storage.sweep operation on the Dashboard). */
export function AdminStorage() {
  const r = useApiGet<{ repos: number; repo_bytes: number; orphans: number }>("/admin/storage");
  const d = r.data;
  return (
    <Box title="Storage">
      {d && <div className="flex flex-col gap-2 p-3 text-[13px]">
        <div className="flex justify-between"><span>Repositories</span><span>{d.repos}</span></div>
        <div className="flex justify-between"><span>Repository data on disk</span><span>{fmtBytes(d.repo_bytes)}</span></div>
        <div className="flex justify-between"><span>Orphaned directories</span><span>{d.orphans}</span></div>
      </div>}
    </Box>
  );
}
