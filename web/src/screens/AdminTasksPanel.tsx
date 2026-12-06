import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";

export type AdminTask = { id: string; kind: string; status: string; result: string; error: string; created_at: string; updated_at: string };

const tone = (s: string) => (s === "done" ? "ok" : s === "failed" ? "err" : "ghost");
const cancellable = (s: string) => s === "queued" || s === "running";
const retryable = (s: string) => s === "failed" || s === "cancelled";
const message = (t: AdminTask) => { try { return (JSON.parse(t.result) as { message?: string }).message ?? ""; } catch { return ""; } };

/**
 * Hook: the recent background tasks (GET /admin/tasks) plus `start(kind)` (POST /admin/tasks), `cancel(id)` and `retry(id)`
 * (POST /admin/tasks/:id/cancel|retry). While any task is queued or running it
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
  const act = (verb: "cancel" | "retry") => async (id: string) => { setErr(""); try { await api("POST", `/admin/tasks/${id}/${verb}`); await load(); } catch (e) { setErr(errorText(e)); } };
  return { tasks, kinds, err, start, cancel: act("cancel"), retry: act("retry") };
}

/**
 * Table of background tasks with kind, status chip, result or error, last update and, when `onCancel` / `onRetry` are given, a Cancel
 * button on queued or running tasks and a Retry button on failed or cancelled ones. Props: `tasks` (null while loading) and an optional `err`.
 */
export function AdminTasksTable({ tasks, err, onCancel, onRetry }: { tasks: AdminTask[] | null; err?: string; onCancel?: (id: string) => void; onRetry?: (id: string) => void }) {
  return (
    <div>
      <div className="px-3"><FormError message={err ?? ""} /></div>
      {tasks && tasks.length === 0 && <EmptyState title="No tasks yet" hint="Maintenance operations you start appear here with their status." />}
      {tasks && tasks.length > 0 && (
        <table className="t"><thead><tr><th>Task</th><th>Status</th><th>Result</th><th>Updated</th><th></th></tr></thead>
          <tbody>{tasks.map((t) => <tr key={t.id}><td><code>{t.kind}</code></td><td><Chip tone={tone(t.status)}>{t.status}</Chip></td><td>{t.error || message(t)}</td><td>{new Date(t.updated_at).toLocaleString()}</td>
            <td className="text-right">
              {onCancel && cancellable(t.status) && <Button sm onClick={() => onCancel(t.id)}>Cancel</Button>}
              {onRetry && retryable(t.status) && <Button sm onClick={() => onRetry(t.id)}>Retry</Button>}
            </td></tr>)}</tbody></table>
      )}
    </div>
  );
}
