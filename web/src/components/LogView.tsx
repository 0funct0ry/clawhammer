import { forwardRef, useRef } from "react";
import type { LogLine } from "../lib/types";
import { useKey } from "../lib/useKey";

/**
 * Mockup `.log` terminal panel: numbered lines coloured by kind (step, dim,
 * e, g, y). `streaming` adds the "streaming over SSE…" tail line.
 * Keys `n` / `p` jump to the next / previous failing (`e`) line and highlight it (SPEC §19.4).
 */
export const LogView = forwardRef<HTMLDivElement, { lines: LogLine[]; streaming?: boolean }>(function LogView({ lines, streaming }, ref) {
  const at = useRef(-1);
  const jump = (dir: 1 | -1) => {
    const fails = lines.flatMap(([c], i) => (c === "e" ? [i] : []));
    if (!fails.length) return;
    const next = dir === 1 ? fails.find((i) => i > at.current) ?? fails[0] : [...fails].reverse().find((i) => i < at.current) ?? fails[fails.length - 1];
    at.current = next;
    document.querySelectorAll("#logbox .ln.sel").forEach((n) => n.classList.remove("sel"));
    const el = document.getElementById(`L${next + 1}`);
    el?.classList.add("sel");
    el?.scrollIntoView?.({ block: "center" });
  };
  useKey("n", () => jump(1));
  useKey("p", () => jump(-1));
  return (
    <div className="log" id="logbox" ref={ref} role="log">
      {lines.map(([c, t], i) => (
        <div className="ln" key={i} id={`L${i + 1}`}><span className="no">{i + 1}</span><span className={`tx ${c}`}>{t}</span></div>
      ))}
      {streaming && <div className="ln"><span className="no" /><span className="tx y">▍ streaming over SSE…</span></div>}
    </div>
  );
});
