import { useCallback, useEffect, useState } from "react";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

export type AdminTask = { id: string; kind: string; status: string; result: string; error: string; created_at: string; updated_at: string };

const tone = (s: string) => (s === "done" ? "ok" : s === "failed" ? "err" : "ghost");
const message = (t: AdminTask) => { try { return (JSON.parse(t.result) as { message?: string }).message ?? ""; } catch { return ""; } };

/**
 * Hook: the recent background tasks (GET /admin/tasks) plus `start(kind)` (POST /admin/tasks). While any task is queued or running it
 * polls every second, so a started operation visibly completes.
 */
export function useAdminTasks() {
  const [tasks, setTasks] = useState<AdminTask[] | null>(null);
  const [kinds, setKinds] = useState<string[]>([]);
  const [err, setErr] = useState("");
  const load = useCallback(() => api<{ tasks: AdminTask[]; kinds: string[] }>("GET", "/admin/tasks").then((r) => { setTasks(r.tasks); setKinds(r.kinds); }, (e) => setErr(errorText(e))), []);
  useEffect(() => { void load(); }, [load]);
  const busy = (tasks ?? []).some((t) => t.status === "queued" || t.status === "running");
  useEffect(() => {
    if (!busy) return;
    const id = setTimeout(() => void load(), 1000);
    return () => clearTimeout(id);
  }, [busy, tasks, load]);
  const start = async (kind: string) => { setErr(""); try { await api("POST", "/admin/tasks", { kind }); await load(); } catch (e) { setErr(errorText(e)); } };
  return { tasks, kinds, err, start };
}

/** Table of background tasks with kind, status chip, result or error and last update. Props: `tasks` (null while loading) and an optional `err`. */
export function AdminTasksTable({ tasks, err }: { tasks: AdminTask[] | null; err?: string }) {
  return (
    <div>
      <div className="px-3"><FormError message={err ?? ""} /></div>
      {tasks && tasks.length === 0 && <EmptyState title="No tasks yet" hint="Maintenance operations you start appear here with their status." />}
      {tasks && tasks.length > 0 && (
        <table className="t"><thead><tr><th>Task</th><th>Status</th><th>Result</th><th>Updated</th></tr></thead>
          <tbody>{tasks.map((t) => <tr key={t.id}><td><code>{t.kind}</code></td><td><Chip tone={tone(t.status)}>{t.status}</Chip></td><td>{t.error || message(t)}</td><td>{new Date(t.updated_at).toLocaleString()}</td></tr>)}</tbody></table>
      )}
    </div>
  );
}
