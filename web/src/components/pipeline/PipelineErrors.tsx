import { useState } from "react";
import { Alert } from "../ui/Alert";
import type { Diag } from "../../lib/pipelines";

/**
 * Errors panel for an invalid Pipeline file: grouped by file, each finding shows `file:line:col`, the rule code, the message and the
 * hint. Clicking a finding calls `onJump(file, line)` so the Source tab can scroll to and flash that line. Warnings are collapsed
 * behind a toggle. Renders nothing when there are no findings.
 */
export function PipelineErrors({ errors, warnings = [], onJump }: { errors: Diag[]; warnings?: Diag[]; onJump?: (file: string, line: number) => void }) {
  const [showWarn, setShowWarn] = useState(false);
  if (errors.length === 0 && warnings.length === 0) return null;
  const group = (list: Diag[]) => {
    const m = new Map<string, Diag[]>();
    for (const d of list) m.set(d.file ?? "", [...(m.get(d.file ?? "") ?? []), d]);
    return [...m.entries()];
  };
  const row = (d: Diag, i: number) => (
    <li key={`${d.code}:${d.line}:${d.col}:${i}`} className="border-t border-border-subtle py-1.5 first:border-0">
      <button type="button" onClick={() => onJump?.(d.file ?? "", d.line)} className="block w-full cursor-pointer bg-transparent p-0 text-left text-[13px]">
        <span className="font-mono text-xs text-muted-foreground">{d.file ? `${d.file}:` : ""}{d.line}:{d.col}</span>{" "}
        <code className="font-mono text-xs">{d.code}</code>
        <span className="block">{d.message}</span>
        {d.hint && <span className="block text-xs text-muted-foreground">{d.hint}</span>}
      </button>
    </li>
  );
  return (
    <div className="mb-3 space-y-2">
      {errors.length > 0 && (
        <Alert variant="destructive" title={`${errors.length} ${errors.length === 1 ? "error" : "errors"} in this Pipeline`}>
          {group(errors).map(([file, list]) => (
            <section key={file} aria-label={file || "Pipeline"}>
              {file && <h4 className="mt-1 font-mono text-xs font-semibold">{file}</h4>}
              <ul className="m-0 list-none p-0">{list.map(row)}</ul>
            </section>
          ))}
        </Alert>
      )}
      {warnings.length > 0 && (
        <div className="text-[13px]">
          <button type="button" aria-expanded={showWarn} onClick={() => setShowWarn(!showWarn)} className="cursor-pointer bg-transparent p-0 text-muted-foreground underline">
            {showWarn ? "Hide" : "Show"} {warnings.length} {warnings.length === 1 ? "warning" : "warnings"}
          </button>
          {showWarn && <Alert variant="warning"><ul className="m-0 list-none p-0">{warnings.map(row)}</ul></Alert>}
        </div>
      )}
    </div>
  );
}
