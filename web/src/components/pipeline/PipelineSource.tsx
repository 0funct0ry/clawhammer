import { useEffect } from "react";
import type { Lang } from "../../lib/highlight";
import type { Diag } from "../../lib/pipelines";
import { CodeView } from "../CodeView";

/**
 * Read-only Pipeline source with line numbers; lines that have an error are tinted and `jump` (a line number from the errors panel)
 * scrolls to that line and flashes it. Uses CodeView, so it never loads the CodeMirror chunk.
 */
export function PipelineSource({ source, format, errors, jump }: { source: string; format: "yaml" | "toml"; errors: Diag[]; jump?: { line: number; n: number } }) {
  const lang: Lang = format;
  useEffect(() => {
    if (!jump) return;
    const el = document.getElementById(`L${jump.line}`);
    el?.scrollIntoView?.({ block: "center" });
    el?.classList.add("flash");
    const id = setTimeout(() => el?.classList.remove("flash"), 1200);
    return () => clearTimeout(id);
  }, [jump]);
  return <CodeView code={source} lang={lang} hl={[...new Set(errors.map((e) => e.line))]} />;
}
