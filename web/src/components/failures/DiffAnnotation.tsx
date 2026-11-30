import { FailureBadge } from "./FailureBadge";
import { Link } from "../../router/Link";
import { logHash, type PrFailure } from "../../lib/failures";

/**
 * An annotation row injected under a diff line (via `DiffView.after` / `FileDiffView.annotate`): severity, tool, rule or test,
 * message as text, new / seen-before badge and a link to the log range. Not persisted; nothing to dismiss between page loads.
 */
export function DiffAnnotation({ f, owner, repo }: { f: PrFailure; owner: string; repo: string }) {
  const hash = logHash(f);
  return (
    <div role="note" data-severity={f.severity} className="flex flex-wrap items-center gap-2 border-l-4 border-destructive bg-destructive-soft px-3 py-1.5 text-xs" style={{ whiteSpace: "normal" }}>
      <b className={f.severity === "error" ? "text-destructive" : f.severity === "warning" ? "text-warning" : "text-muted-foreground"}>{f.severity}</b>
      <span className="text-muted-foreground">{f.tool}{f.rule ? ` · ${f.rule}` : ""}{f.test ? ` · ${f.test}` : ""}</span>
      <span className="min-w-0 flex-1 break-words">{f.message}</span>
      <FailureBadge firstSeenRun={f.first_seen_run} runNumber={f.runNumber} />
      {hash && f.jobId && <Link to={`/${owner}/${repo}/runs/${f.runNumber}/jobs/${f.jobId}${hash}`}>View in log</Link>}
    </div>
  );
}
