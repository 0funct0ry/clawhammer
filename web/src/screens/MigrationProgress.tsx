import { useCallback, useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { FormError } from "../components/FormError";
import { PageContainer } from "../components/layout/PageContainer";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { migrationDone, type Migration } from "../lib/migrations";
import { Link } from "../router/Link";

/**
 * `/migrations/{id}`: the migration's status, one progress line per phase (done of total), its
 * warnings and, when it failed, the error with Retry. Polls every two seconds until the migration ends;
 * a running one can be cancelled (keeping or deleting the half-imported Repository).
 */
export function MigrationProgress({ id, pollMs = 2000 }: { id: string; pollMs?: number }) {
  const [m, setM] = useState<Migration | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => api<Migration>("GET", `/migrations/${id}`).then(setM, (e) => setErr(errorText(e))), [id]);
  useEffect(() => { void load(); }, [load]);
  useEffect(() => {
    if (!m || migrationDone(m)) return;
    const t = setTimeout(() => void load(), pollMs);
    return () => clearTimeout(t);
  }, [m, load, pollMs]);
  const act = async (path: string, body?: unknown) => { setErr(""); try { await api("POST", `/migrations/${id}/${path}`, body); await load(); } catch (e) { setErr(errorText(e)); } };
  if (!m) return <PageContainer size="default"><FormError message={err} />{!err && <p className="sub" role="status">Loading…</p>}</PageContainer>;
  const tone = m.status === "completed" ? "ok" : m.status === "failed" ? "err" : "ghost";
  const repo = m.repo ? `${m.repo.owner}/${m.repo.name}` : "";
  return (
    <PageContainer size="default">
      <h1 className="mb-1 mt-0 text-xl font-bold tracking-tight">Migration from {m.source_owner}/{m.source_name}</h1>
      <p className="sub"><Chip tone={tone}>{m.status}</Chip> {m.phase && !migrationDone(m) ? `· ${m.phase}` : ""} {m.as_mirror && "· pull Mirror"}</p>
      <FormError message={err || m.error} />
      <ul aria-label="Progress" style={{ listStyle: "none", padding: 0 }}>
        {Object.entries(m.progress ?? {}).map(([k, v]) => <li key={k}>{k}: {v.done} of {v.total < 0 ? "?" : v.total}</li>)}
      </ul>
      {m.warning_count > 0 && <details><summary>{m.warning_count} warnings</summary><ul>{(m.warnings ?? []).map((w, i) => <li key={i}>{w}</li>)}</ul></details>}
      <div className="row">
        {m.status === "failed" && <Button variant="pri" onClick={() => act("retry")}>Retry</Button>}
        {(m.status === "queued" || m.status === "running") && <>
          <Button onClick={() => act("cancel", { delete_repo: false })}>Cancel and keep the Repository</Button>
          <Button onClick={() => act("cancel", { delete_repo: true })}>Cancel and delete it</Button>
        </>}
        {m.status === "completed" && repo && <Link to={`/${repo}`}>Open {repo}</Link>}
      </div>
    </PageContainer>
  );
}
