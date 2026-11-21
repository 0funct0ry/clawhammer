import { useState } from "react";
import { Box } from "../components/Box";
import { CodeView } from "../components/CodeView";
import { StatusIcon } from "../components/StatusIcon";
import { Tabs } from "../components/Tabs";
import { toast } from "../components/toastBus";
import { POL, POLICY_TOML } from "../mock/data";
import { PolicyExplain } from "./PolicyExplain";

const REQS: [string, string, boolean][] = [
  ["Plan before code", "Pushes wait for an approved Plan and stay within its files", true],
  ["Lease on the Issue", "Agents must hold the Issue’s Lease to push or open a PR for it", true],
  ["Generated-by trailer", "Every Agent commit names the Agent", true],
  ["User approval to merge", "Agent-authored PRs need at least one approval from a User", true],
  ["Secrets in Agent-triggered Runs", "Off: Agent Runs get no Secrets", false],
];

/** Settings › Agents and policy (mockup `V.policy`): tier switch, Form/TOML views, Allow/Protected/Deny columns, Requirements and the explainer. */
export function SettingsPolicy() {
  const [tier, setTier] = useState("act");
  const [view, setView] = useState("form");
  return (
    <div>
      <h2 className="h1" style={{ fontSize: 17 }}>Autonomy Policy</h2>
      <p className="sub">Overrides the northwind Organization defaults. Stored on the server, so an Agent can never edit its own guardrails. Version 7, edited by Daniel Brooks yesterday.</p>
      <div className="row" style={{ margin: "14px 0" }}>
        <div className="tier" role="radiogroup" aria-label="Default tier">{["off", "suggest", "act"].map((t) => <button key={t} role="radio" aria-checked={tier === t} className={tier === t ? "on" : ""} onClick={() => { setTier(t); toast(`Default tier set to ${t} (mock)`); }}>{t}</button>)}</div>
        <span className="hint">Default tier for Agents on atlas-api. fixer and warden are overridden to suggest.</span>
        <span style={{ flex: 1 }} />
        <Tabs variant="tabs" style={{ borderRadius: 7, border: "1px solid var(--line)" }} active={view} onSelect={setView} items={[{ id: "form", label: "Form" }, { id: "toml", label: "TOML" }]} />
      </div>
      {view === "toml" ? <Box><CodeView code={POLICY_TOML} lang="toml" /></Box> : <>
        <div className="pcols">
          <div className="pcol"><h4><StatusIcon s="ok" />Allow</h4><span className="hint">Direct pushes in act tier</span>{POL.allow.map((g) => <code key={g}>{g}</code>)}</div>
          <div className="pcol" style={{ borderColor: "var(--straw)" }}><h4><StatusIcon s="warn" />Protected</h4><span className="hint">Pull Request plus a User's approval</span>{POL.protected.map((g) => <code key={g}>{g}</code>)}</div>
          <div className="pcol" style={{ borderColor: "var(--err)" }}><h4><StatusIcon s="err" />Deny</h4><span className="hint">Never, in any tier</span>{POL.deny.map((g) => <code key={g}>{g}</code>)}</div>
        </div>
        <Box title="Requirements" style={{ marginTop: 12 }}><div className="list">
          {REQS.map(([t, d, on]) => <label key={t} style={{ display: "flex", gap: 10, alignItems: "center", padding: "8px 12px", borderBottom: "1px solid var(--line2)" }}><input type="checkbox" defaultChecked={on} /><div><div className="t">{t}</div><div className="m">{d}</div></div></label>)}
        </div></Box>
      </>}
      <PolicyExplain />
    </div>
  );
}
