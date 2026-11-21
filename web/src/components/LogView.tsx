import { forwardRef } from "react";
import type { LogLine } from "../mock/data";

/**
 * Mockup `.log` terminal panel: numbered lines coloured by kind (step, dim,
 * e, g, y). `streaming` adds the "streaming over SSE…" tail line.
 */
export const LogView = forwardRef<HTMLDivElement, { lines: LogLine[]; streaming?: boolean }>(function LogView({ lines, streaming }, ref) {
  return (
    <div className="log" id="logbox" ref={ref} role="log">
      {lines.map(([c, t], i) => (
        <div className="ln" key={i} id={`L${i + 1}`}><span className="no">{i + 1}</span><span className={`tx ${c}`}>{t}</span></div>
      ))}
      {streaming && <div className="ln"><span className="no" /><span className="tx y">▍ streaming over SSE…</span></div>}
    </div>
  );
});
