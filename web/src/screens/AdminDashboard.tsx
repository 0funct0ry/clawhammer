import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Progress } from "../components/ui/Progress";
import { useApiGet } from "../lib/useApiGet";
import { AdminTasksTable, useAdminTasks } from "./AdminTasksPanel";

type Stats = { users: number; orgs: number; repos: number; issues: number; pulls: number; sessions: number; repo_bytes: number; db: string; version: string; uptime_seconds: number; goroutines: number; heap_bytes: number; sys_bytes: number; queue_depth?: number; tasks_pending?: number };

export const fmtBytes = (n: number) => (n < 1024 ? `${n} B` : n < 1048576 ? `${(n / 1024).toFixed(1)} KB` : n < 1073741824 ? `${(n / 1048576).toFixed(1)} MB` : `${(n / 1073741824).toFixed(2)} GB`);
const fmtUptime = (s: number) => (s < 3600 ? `${Math.floor(s / 60)}m` : s < 86400 ? `${Math.floor(s / 3600)}h ${Math.floor((s % 3600) / 60)}m` : `${Math.floor(s / 86400)}d`);

/**
 * Admin › Dashboard: real instance totals (GET /admin/stats), process gauges (memory, goroutines) and the maintenance operations
 * (repo.gc, ssh.resync, auth.sweep, storage.sweep). Each button starts a background task; its status updates in the table below.
 */
export function AdminDashboard() {
  const s = useApiGet<Stats>("/admin/stats");
  const { tasks, kinds, err, start, cancel, retry } = useAdminTasks();
  const d = s.data;
  const busy = (tasks ?? []).some((t) => t.status === "queued" || t.status === "running");
  return (
    <>
      <Box title="Instance">
        {d && <div className="grid gap-3 p-3 sm:grid-cols-3">
          {([["Users", d.users], ["Organizations", d.orgs], ["Repositories", d.repos], ["Issues", d.issues], ["Pull Requests", d.pulls], ["Active sessions", d.sessions]] as const).map(([k, v]) => (
            <div key={k}><div className="text-xs text-muted-foreground">{k}</div><div className="text-xl">{v}</div></div>))}
        </div>}
      </Box>
      <Box title="Resources">
        {d && <div className="flex flex-col gap-3 p-3 text-[13px]">
          <div><div className="mb-1 flex justify-between"><span>Memory in use</span><span>{fmtBytes(d.heap_bytes)} of {fmtBytes(d.sys_bytes)}</span></div><Progress label="Memory in use" value={(d.heap_bytes / d.sys_bytes) * 100} /></div>
          <div className="flex justify-between"><span>Repository storage</span><span>{fmtBytes(d.repo_bytes)}</span></div>
          <div className="flex justify-between"><span>Queue</span><span>{d.queue_depth ?? 0} Jobs waiting · {d.tasks_pending ?? 0} tasks running</span></div>
          <div className="flex justify-between"><span>Goroutines</span><span>{d.goroutines}</span></div>
          <div className="flex justify-between"><span>Database</span><span>{d.db}</span></div>
          <div className="flex justify-between"><span>Version · uptime</span><span data-volatile>{d.version} · {fmtUptime(d.uptime_seconds)}</span></div>
        </div>}
      </Box>
      <Box title="Maintenance operations">
        <div className="flex flex-wrap gap-2 p-3">{kinds.map((k) => <Button key={k} disabled={busy} onClick={() => start(k)}>{k}</Button>)}</div>
        <AdminTasksTable tasks={tasks} err={err} onCancel={cancel} onRetry={retry} />
      </Box>
    </>
  );
}
