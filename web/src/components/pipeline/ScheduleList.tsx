import { useCallback, useEffect, useState } from "react";
import { Button } from "../ui/Button";
import { toast } from "../toastBus";
import { api } from "../../lib/api";
import { errorText } from "../../lib/errorText";
import { formatInZone, type ScheduleJson } from "../../lib/schedules";
import { Link } from "../../router/Link";

/**
 * The registered schedule entries of a Pipeline (Triggers tab): cron text, zone, branch, the next fire time
 * in the entry's zone and in the viewer's, the last scheduled Run (link) and a "Run now" button that starts the
 * entry immediately (write access; it does not change the next fire time). Renders nothing when none are registered.
 */
export function ScheduleList({ owner, repo, stem }: { owner: string; repo: string; stem: string }) {
  const base = `/repos/${owner}/${repo}/pipelines/${stem}/schedules`;
  const [rows, setRows] = useState<ScheduleJson[]>([]);
  const [busy, setBusy] = useState<number | null>(null);
  const load = useCallback(() => api<{ schedules: ScheduleJson[] }>("GET", base).then((r) => setRows(r.schedules), () => setRows([])), [base]);
  useEffect(() => { void load(); }, [load]);
  const viewerZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const runNow = async (i: number) => {
    setBusy(i);
    try {
      const run = await api<{ number: number }>("POST", `${base}/${i}/run`);
      toast(`Started Run #${run.number}`);
      await load();
    } catch (e) { toast(errorText(e), "error"); }
    setBusy(null);
  };
  if (rows.length === 0) return null;
  return (
    <div className="mt-3">
      <h4 className="m-0 mb-1 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Schedules</h4>
      <ul aria-label="Schedules" className="m-0 list-none divide-y divide-border-subtle p-0 text-[13px]">
        {rows.map((s) => (
          <li key={s.index} className="flex flex-wrap items-center gap-x-4 gap-y-1 py-2">
            <span><code>{s.cron}</code> <span className="text-muted-foreground">{s.timezone} on {s.branch}</span></span>
            <span className="flex-1">
              {s.next_at ? <>Next: {formatInZone(s.next_at, s.timezone)}{viewerZone !== s.timezone && <span className="text-muted-foreground"> ({formatInZone(s.next_at, viewerZone)})</span>}</> : <span className="text-muted-foreground">Not scheduled</span>}
              {s.last_run_number ? <> · Last: <Link to={`/${owner}/${repo}/runs/${s.last_run_number}`} className="underline">Run #{s.last_run_number}</Link></> : null}
            </span>
            <Button size="sm" variant="outline" disabled={busy === s.index} onClick={() => runNow(s.index)} aria-label={`Run schedule #${s.index + 1} now`}>Run now</Button>
          </li>
        ))}
      </ul>
    </div>
  );
}
