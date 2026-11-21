import { useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Link } from "../router/Link";
import { TRAJ, repoBase, type TrajKind } from "../mock/data";

const GLYPH: Record<TrajKind, string> = { note: "N", thought: "T", tool_call: "→", edit: "E", command: "$", test: "✓" };

/** PR Trajectory tab (mockup): summary banner, kind filter, Expand all, and clickable steps that reveal their details. */
export function PrTrajectory() {
  const [kind, setKind] = useState("all");
  const [open, setOpen] = useState<Set<number>>(new Set());
  const toggle = (i: number) => setOpen((s) => { const n = new Set(s); n.has(i) ? n.delete(i) : n.add(i); return n; });
  return (
    <>
      <div className="banner v"><b>Trajectory</b><span>uploaded by scout (claude-code) via MCP, 13 steps, 4 commands, 2 test iterations, 4m 11s</span><span style={{ flex: 1 }} /><span className="hint">Thoughts are collapsed by Repository setting</span></div>
      <div className="row" style={{ marginBottom: 8, gap: 6 }}>
        {["all", "note", "thought", "tool_call", "edit", "command", "test"].map((k) => <Button key={k} sm variant={kind === k ? "pri" : "default"} onClick={() => setKind(k)}>{k}</Button>)}
        <span style={{ flex: 1 }} /><Button sm onClick={() => setOpen(new Set(TRAJ.map((_, i) => i)))}>Expand all</Button>
      </div>
      <Box className="traj">
        {TRAJ.map(([t, k, ti, b, f], i) => (kind === "all" || kind === k) && (
          <div key={i} className={`stepx${open.has(i) ? " open" : ""}`} data-k={k} onClick={() => toggle(i)} role="button" tabIndex={0} onKeyDown={(e) => e.key === "Enter" && toggle(i)}>
            <span className="tt">+{(t / 1000).toFixed(1)}s</span><span className={`kd ${k}${f ? " f" : ""}`}>{GLYPH[k]}</span><span>{ti}</span>
            <span className="hint">{k === "edit" ? <Link to={`${repoBase}/pulls/57/files`} onClick={(e) => e.stopPropagation()}>view diff</Link> : k === "command" ? <Link to={`${repoBase}/runs/318`} onClick={(e) => e.stopPropagation()}>run</Link> : null}</span>
            <div className="body">{b || "(no details)"}</div>
          </div>
        ))}
      </Box>
    </>
  );
}
