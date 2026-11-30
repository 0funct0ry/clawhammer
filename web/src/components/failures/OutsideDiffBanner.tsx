import { DiffAnnotation } from "./DiffAnnotation";
import type { PrFailure } from "../../lib/failures";

/** Collapsed per-file banner listing findings on lines outside the diff, plus a note when inline annotations were capped. */
export function OutsideDiffBanner({ findings, hidden, owner, repo }: { findings: PrFailure[]; hidden: number; owner: string; repo: string }) {
  const total = findings.length + hidden;
  if (total === 0) return null;
  return (
    <details className="border-b border-border px-3 py-1.5 text-xs">
      <summary className="cursor-pointer font-semibold">{total} {total === 1 ? "finding" : "findings"} outside the changed lines</summary>
      {hidden > 0 && <p className="m-0 py-1 text-muted-foreground">{hidden} more annotations are not shown inline (limit 50 per file).</p>}
      <div className="mt-1 flex flex-col gap-1">{findings.map((f, i) => <div key={`${f.fingerprint}:${i}`}>{f.line ? <code className="text-muted-foreground">line {f.line}</code> : null}<DiffAnnotation f={f} owner={owner} repo={repo} /></div>)}</div>
    </details>
  );
}
