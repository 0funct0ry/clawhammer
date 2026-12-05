import { useState } from "react";
import { Box } from "../Box";
import { Button } from "../Button";
import { Chip } from "../Chip";
import { Input } from "../Input";
import { api } from "../../lib/api";
import { errorText } from "../../lib/errorText";
import { EXPLAIN_ACTIONS } from "../../lib/policy";
import { FormRow } from "../ui/FormRow";

interface Explanation {
  agent: string; tier: string; allow: boolean; paused: boolean;
  results: { subject?: string; allow: boolean; rule?: string; detail: string; match?: string }[];
}

/**
 * "What can this Agent do?": pick an Agent, an action, a branch and paths, and see the decision per path with the
 * rule and policy pattern that decided it (GET …/policy/explain). Nothing is recorded or changed.
 */
export function PolicyExplainer({ owner, repo }: { owner: string; repo: string }) {
  const [agent, setAgent] = useState("");
  const [action, setAction] = useState<string>("push");
  const [ref, setRef] = useState("");
  const [paths, setPaths] = useState("");
  const [out, setOut] = useState<Explanation | null>(null);
  const [err, setErr] = useState("");
  const ask = async () => {
    setErr(""); setOut(null);
    const q = new URLSearchParams({ principal: agent, action });
    if (ref) q.set("ref", ref);
    if (paths) q.set("paths", paths.split("\n").join(",").replace(/\s+/g, ""));
    try { setOut(await api<Explanation>("GET", `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/policy/explain?${q}`)); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Box title="What can this Agent do?">
      <div className="px-3 pb-3">
        <FormRow label="Agent" htmlFor="x-agent"><Input id="x-agent" value={agent} placeholder="scout" onChange={(e) => setAgent(e.target.value)} /></FormRow>
        <FormRow label="Action">
          <div className="row" role="radiogroup" aria-label="Action">
            {EXPLAIN_ACTIONS.map((a) => <button key={a} type="button" role="radio" aria-checked={action === a} className={`btn sm ${action === a ? "pri" : ""}`} onClick={() => setAction(a)}>{a}</button>)}
          </div>
        </FormRow>
        <FormRow label="Branch" htmlFor="x-ref"><Input id="x-ref" value={ref} placeholder="main" onChange={(e) => setRef(e.target.value)} /></FormRow>
        <FormRow label="Paths" help="One per line." htmlFor="x-paths"><textarea id="x-paths" className="input font-mono" rows={3} value={paths} placeholder="Dockerfile" onChange={(e) => setPaths(e.target.value)} /></FormRow>
        <Button variant="pri" disabled={!agent.trim()} onClick={ask}>Explain</Button>
        {err && <p role="alert" style={{ color: "var(--destructive)" }}>{err}</p>}
        {out && (
          <div role="status" className="mt-3">
            <p><Chip tone={out.allow ? "ok" : "err"}>{out.allow ? "allowed" : "denied"}</Chip> {out.agent} · tier {out.tier}{out.paused ? " · paused" : ""}</p>
            <ul className="m-0 list-none p-0">
              {out.results.map((r, i) => (
                <li key={i} className="border-t border-border py-2 text-[13px]">
                  <Chip tone={r.allow ? "ok" : "err"}>{r.allow ? "ok" : r.rule}</Chip> <code>{r.subject || "(action)"}</code>{r.match && <> · matches <code>{r.match}</code></>}
                  <div className="text-xs text-muted-foreground">{r.detail}</div>
                </li>
              ))}
            </ul>
          </div>
        )}
      </div>
    </Box>
  );
}
