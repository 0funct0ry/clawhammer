import { failureRanges, logHash, type FailureEntry } from "../../lib/failures";

/**
 * Collapsed strip above a Job's log: how many findings the Job has, with one jump link per finding that has a log range
 * (plain `#L…` anchors, which the log view follows). Renders nothing when the Job has no findings.
 */
export function FailuresStrip({ entries }: { entries: FailureEntry[] }) {
  if (entries.length === 0) return null;
  const ranges = failureRanges(entries).length;
  return (
    <details className="border-b border-border px-3 py-1.5 text-xs" aria-label="Failures">
      <summary className="cursor-pointer font-semibold"><span aria-live="polite">{entries.length} {entries.length === 1 ? "failure" : "failures"}</span>{ranges > 0 && <span className="font-normal text-muted-foreground"> · n / p to step through</span>}</summary>
      <ul className="m-0 mt-1 list-none p-0">
        {entries.map((f) => {
          const h = logHash(f);
          const label = f.test || f.rule || f.message;
          return <li key={f.fingerprint} className="truncate py-0.5">{h ? <a href={h}>{label}</a> : label}{f.path && <code className="ml-2 text-muted-foreground">{f.path}{f.line ? `:${f.line}` : ""}</code>}</li>;
        })}
      </ul>
    </details>
  );
}
