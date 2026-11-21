import { useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Dialog } from "../components/Dialog";
import { Input } from "../components/Input";
import { StatusIcon } from "../components/StatusIcon";
import { Who } from "../components/Who";
import { toast } from "../components/toastBus";
import { runStore } from "../lib/runStream";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";
import { RUNS, person } from "../mock/data";

/** Run list (mockup `V.runs`): Pipelines sidebar (All, ci yaml, release toml), Run Pipeline dialog, and the live Runs table; rows open the Run. */
export function RunList({ owner, repo }: { owner: string; repo: string }) {
  const navigate = useNavigate();
  const run = runStore.use();
  const [pipe, setPipe] = useState("all");
  const [open, setOpen] = useState(false);
  const rows = RUNS.filter((r) => pipe === "all" || r.p === pipe);
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="runs" />
      <div className="grid2" style={{ gridTemplateColumns: "200px 1fr" }}>
        <aside className="side">
          <section><h5>Pipelines</h5>
            {[["all", "All Runs", ""], ["ci", "ci", "yaml"], ["release", "release", "toml"]].map(([k, l, f]) => (
              <button key={k} className={`nav${pipe === k ? " on" : ""}`} onClick={() => setPipe(k)}>{l}{f && <span className="n">{f}</span>}</button>
            ))}
          </section>
          <section><Button style={{ width: "100%" }} onClick={() => setOpen(true)}>Run Pipeline</Button></section>
        </aside>
        <Box plain title={<b>Runs</b>} right="live">
          <table className="t">
            <thead><tr><th /><th>Run</th><th>Branch</th><th>Trigger</th><th>Duration</th><th /></tr></thead>
            <tbody>
              {rows.map((r) => (
                <tr key={r.n} data-row="" onClick={() => navigate(`/${owner}/${repo}/runs/${r.n}`)} style={{ cursor: "pointer" }}>
                  <td><StatusIcon s={r.n === 318 && run.done ? "err" : r.st} /></td><td><b>{r.p} #{r.n}</b></td><td><code>{r.br}</code></td>
                  <td>{r.tr}{person(r.by) && <> by {person(r.by)?.agent ? <Who k={r.by} /> : person(r.by)?.name}</>}</td>
                  <td>{r.dur}</td><td className="hint">{r.n === 318 && run.done ? "just now" : r.age}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </Box>
      </div>
      <Dialog open={open} title="Run Pipeline" onClose={() => setOpen(false)} footer={<><Button onClick={() => setOpen(false)}>Cancel</Button><Button variant="pri" onClick={() => { setOpen(false); toast("Run queued: ci on main"); }}>Run</Button></>}>
        <div className="form">
          <div className="field"><label>Pipeline</label><div className="tier"><button className="on">ci</button><button>release</button></div></div>
          <div className="field"><label htmlFor="rp-ref">Ref</label><Input id="rp-ref" defaultValue="main" /></div>
        </div>
      </Dialog>
    </div>
  );
}
