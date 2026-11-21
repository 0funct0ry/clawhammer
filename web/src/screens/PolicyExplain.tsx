import { useEffect, useState } from "react";
import { Button } from "../components/Button";
import { Input } from "../components/Input";
import { Menu } from "../components/Menu";
import { StatusIcon } from "../components/StatusIcon";
import { explain } from "../lib/policy";

/** "What can this Agent do?" panel (mockup): pick Agent, branch and paths; each path gets allow / PR / deny with its rule code. Runs once on mount, like the mockup. */
export function PolicyExplain() {
  const [agent, setAgent] = useState("scout");
  const [branch, setBranch] = useState("fix/retry");
  const [paths, setPaths] = useState("internal/retry/backoff.go, Dockerfile, deploy/prod/app.yaml, scripts/seed.sh");
  const [out, setOut] = useState(() => explain(agent, branch, paths));
  useEffect(() => { setOut(explain(agent, branch, paths)); }, [agent]); // eslint-disable-line react-hooks/exhaustive-deps
  return (
    <div className="box" style={{ marginTop: 14, padding: "12px 14px" }}>
      <b>What can this Agent do?</b>
      <p className="hint" style={{ margin: "2px 0 10px" }}>Same answer the Agent gets from <code>policy_explain</code>.</p>
      <div className="explain">
        <div className="field"><label>Agent</label><Menu label="Agent" triggerClass="input" trigger={<span style={{ display: "flex", justifyContent: "space-between", width: "100%" }}>{agent}<span>▾</span></span>} items={["scout", "fixer"].map((a) => ({ id: a, label: a, onSelect: () => setAgent(a) }))} /></div>
        <div className="field"><label htmlFor="exB">Branch</label><Input id="exB" value={branch} onChange={(e) => setBranch(e.target.value)} /></div>
        <div className="field"><label htmlFor="exP">Paths (comma separated)</label><Input id="exP" value={paths} onChange={(e) => setPaths(e.target.value)} /></div>
        <Button variant="pri" onClick={() => setOut(explain(agent, branch, paths))}>Explain</Button>
      </div>
      <div className="verdict" aria-label="Verdict">
        <div className="hint" style={{ padding: "6px 0", borderBottom: 0 }}>{agent} ({out.tier}) pushing to <code>{branch}</code></div>
        {out.rows.map((r) => <div key={r.path}><StatusIcon s={r.d === "allow" ? "ok" : r.d === "deny" ? "err" : "warn"} /><code style={{ minWidth: 200 }}>{r.path}</code><code className="hint">{r.rule}</code><span className="hint">{r.why}</span></div>)}
      </div>
    </div>
  );
}
