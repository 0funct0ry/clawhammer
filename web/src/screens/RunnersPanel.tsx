import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { EmptyState } from "../components/EmptyState";
import { toast } from "../components/toastBus";
import { Badge, type BadgeVariant } from "../components/ui/Badge";
import { DropdownMenu } from "../components/ui/DropdownMenu";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { ago, type RegTokenJson, type RunnerJson } from "../lib/runners";
import { Link } from "../router/Link";
import { NewRunnerDialog } from "./NewRunnerDialog";
import { RegistrationTokensTable } from "./RegistrationTokensTable";
import { RemoveRunnerDialog } from "./RemoveRunnerDialog";

const dot: Record<RunnerJson["status"], string> = { online: "bg-success", offline: "bg-muted-foreground", unavailable: "bg-warning", disabled: "bg-destructive" };
const scopeLabel = { site: "site", owner: "owner", repo: "repository" } as const;
const scopeTone: Record<RunnerJson["scope"], BadgeVariant> = { site: "info", owner: "secondary", repo: "default" };

/**
 * The Runners list shared by Repository, Organization, personal and Admin settings (`base` = `/repos/o/r`, `/orgs/acme`, `/user` or ""
 * for the site). Per Runner: status dot (online, offline, unavailable, disabled) with the reason, name, scope badge, label chips,
 * version, OS/arch, concurrency, current Jobs (links), last seen and a menu to Disable/Enable or Remove (the embedded Runner can only
 * be disabled). Inherited Runners of a Repository are read-only. "New Runner" generates a registration token; the token table lists them.
 * The list refreshes every 5 seconds.
 */
export function RunnersPanel({ base }: { base: string }) {
  const path = `${base}/runners`;
  const [runners, setRunners] = useState<RunnerJson[] | null>(null);
  const [tokens, setTokens] = useState<RegTokenJson[]>([]);
  const [err, setErr] = useState("");
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState<RunnerJson | null>(null);
  const load = useCallback(() => api<{ runners: RunnerJson[]; registration_tokens: RegTokenJson[] }>("GET", path).then((r) => { setErr(""); setRunners(r.runners); setTokens(r.registration_tokens); }, (e) => { setRunners(null); setErr(errorText(e)); }), [path]);
  useEffect(() => { void load(); const t = setInterval(() => void load(), 5000); return () => clearInterval(t); }, [load]);
  const act = async (fn: () => Promise<unknown>, done: string) => { try { await fn(); toast(done); } catch (e) { setErr(errorText(e)); } await load(); };
  return (
    <div>
      <div className="row" style={{ padding: "10px 14px", justifyContent: "space-between" }}>
        <span className="hint">Runners take Jobs from the queue. Labels are declared by the Runner itself.</span>
        <Button variant="pri" onClick={() => setAdding(true)}>New Runner</Button>
      </div>
      {err && <p role="alert" style={{ color: "var(--destructive)", padding: "0 14px" }}>{err}</p>}
      {runners && runners.length === 0 && <EmptyState title="No Runners yet" hint="Create a registration token with New Runner, then run the command it shows on the machine that should execute Jobs." />}
      {runners && runners.length > 0 && (
        <table className="t t-actions">
          <thead><tr><th>Runner</th><th>Scope</th><th>Labels</th><th>Version</th><th>Jobs</th><th>Last seen</th><th /></tr></thead>
          <tbody>{runners.map((r) => (
            <tr key={r.id}>
              <td>
                <span className="inline-flex items-center gap-2"><span aria-hidden className={`inline-block size-2 rounded-full ${dot[r.status]}`} /><b>{r.name}</b> <span className="text-xs text-muted-foreground">{r.status}</span></span>
                {r.status_detail && <div className="text-xs text-muted-foreground">{r.status_detail}</div>}
                {r.kind === "embedded" && <div className="text-xs text-muted-foreground">embedded, {r.executor}</div>}
              </td>
              <td><Badge variant={scopeTone[r.scope]}>{scopeLabel[r.scope]}</Badge>{r.inherited && <div className="text-xs text-muted-foreground">available to this Repository</div>}</td>
              <td><span className="flex flex-wrap gap-1">{r.labels.map((l) => <Badge key={l} variant="outline">{l}</Badge>)}</span></td>
              <td>{r.version || "–"}<div className="text-xs text-muted-foreground">{[r.os, r.arch].filter(Boolean).join("/")} · {r.max_concurrency} at a time</div></td>
              <td>{r.current_jobs.length === 0 ? "idle" : r.current_jobs.map((j) => <div key={j.job_id}><Link to={`/${j.repo}/runs/${j.run_number}/jobs/${j.job_id}`}>{j.repo} #{j.run_number}</Link></div>)}</td>
              <td>{ago(r.last_seen_at)}</td>
              <td>{!r.inherited && (
                <DropdownMenu label={`Actions for ${r.name}`} align="end" trigger="⋯" items={[
                  { label: r.disabled ? "Enable" : "Disable", onSelect: () => void act(() => api("PATCH", `/runners/${r.id}`, { disabled: !r.disabled }), r.disabled ? "Runner enabled" : "Runner disabled") },
                  ...(r.kind === "embedded" ? [] : [{ type: "separator" as const }, { label: "Remove…", destructive: true, onSelect: () => setRemoving(r) }]),
                ]} />
              )}</td>
            </tr>
          ))}</tbody>
        </table>
      )}
      <RegistrationTokensTable tokens={tokens} onRevoke={(t) => void act(() => api("DELETE", `/runners/registration_tokens/${t.id}`), "Token revoked")} />
      <NewRunnerDialog open={adding} base={base} onClose={() => { setAdding(false); void load(); }} onCreated={() => void load()} />
      <RemoveRunnerDialog runner={removing} onClose={() => setRemoving(null)} onConfirm={(r) => { setRemoving(null); void act(() => api("DELETE", `/runners/${r.id}`), "Runner removed"); }} />
    </div>
  );
}
