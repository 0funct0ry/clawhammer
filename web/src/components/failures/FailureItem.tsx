import { FailureBadge } from "./FailureBadge";
import { Link } from "../../router/Link";
import { fileLink, logHash, type FlatFailure } from "../../lib/failures";

const ICON = { error: "✕", warning: "!", note: "i" } as const;

/**
 * One finding: severity icon, test name or rule, message, `path:line`, Job chip, new / seen-before badge,
 * **View in log** (Job page at the finding's log range) and **Open file** (code browser at the Run's commit).
 * Messages render as text; the excerpt sits in a collapsed `<pre>`.
 */
export function FailureItem({ f, runNumber, owner, repo, sha }: { f: FlatFailure; runNumber: number; owner: string; repo: string; sha: string }) {
  const hash = logHash(f);
  const label = f.matrix && Object.keys(f.matrix).length ? `${f.jobKey} ${Object.values(f.matrix).join(" ")}` : f.jobKey;
  const file = fileLink(owner, repo, sha, f);
  return (
    <li className="flex flex-col gap-1 border-b border-border px-3 py-2 text-[13px]" data-severity={f.severity}>
      <div className="flex flex-wrap items-center gap-2">
        <span aria-label={f.severity} className={f.severity === "error" ? "text-destructive" : f.severity === "warning" ? "text-warning" : "text-muted-foreground"}>{ICON[f.severity]}</span>
        <b className="break-all">{f.test || f.rule || f.tool}</b>
        {f.path && <code className="text-xs">{f.path}{f.line ? `:${f.line}` : ""}</code>}
        <span className="rounded border border-border px-1.5 text-[11px]">{label}</span>
        <FailureBadge firstSeenRun={f.first_seen_run} runNumber={runNumber} />
        {f.occurrences && f.occurrences > 1 ? <span className="text-xs text-muted-foreground">×{f.occurrences}</span> : null}
        <span className="flex-1" />
        {hash && <Link to={`/${owner}/${repo}/runs/${runNumber}/jobs/${f.jobId}${hash}`}>View in log</Link>}
        {file && <Link to={file}>Open file</Link>}
      </div>
      <p className="m-0 whitespace-pre-wrap break-words">{f.message}</p>
      {f.excerpt && <details><summary className="cursor-pointer text-xs text-muted-foreground">Output</summary><pre className="m-0 overflow-auto text-xs">{f.excerpt}</pre></details>}
    </li>
  );
}
