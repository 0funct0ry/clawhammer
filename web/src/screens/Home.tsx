import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { Label } from "../components/Label";
import { StatusIcon } from "../components/StatusIcon";
import { useShowAgents } from "../lib/agentFeatures";
import { greeting } from "../lib/greeting";
import { runStore } from "../lib/runStream";
import { useUser } from "../lib/session";
import { Link } from "../router/Link";
import { ISSUES, PULLS, person, repoBase } from "../mock/data";

const SPARK = [18, 20, 16, 22, 19, 21, 20, 8, 22, 20, 19, 21, 22, 20, 18, 21, 22, 20, 21, 22];

/** Home (mockup `V.home`): greeting, Review queue, Plans awaiting your decision*, Running now with the main sparkline, assigned Issues and Agent activity*. */
export function Home() {
  const user = useUser();
  const [agents] = useShowAgents();
  const run = runStore.use();
  const g = greeting();
  return (
    <div className="page">
      <h1 className="h1">{g.hello}, {user?.display_name.split(" ")[0] ?? "there"}</h1>
      <p className="sub">{g.date}. Two reviews{agents ? " and one Plan are" : " are"} waiting on you.</p>
      <div className="grid3" style={{ marginTop: 18 }}>
        <Box title="Review queue" right="2"><div className="list">
          {PULLS.slice(0, 2).map((p) => (
            <Link key={p.n} to={`${repoBase}/pulls/${p.n}`} data-row=""><StatusIcon s={p.draft ? "draft" : "pr"} /><div><div className="t">{p.t}</div><div className="m">atlas-api #{p.n}, {p.agent ? `by agent ${p.by}` : `by ${person(p.by)?.name}`}</div></div></Link>
          ))}
        </div></Box>
        {agents && <Box title="Plans awaiting your decision" right="1"><div className="list">
          <Link to={`${repoBase}/issues/51`} data-row=""><StatusIcon s="open" /><div><div className="t">Token overrides for rate limiter</div><div className="m">atlas-api #51, proposed by fixer, 6 files</div></div><span className="end"><Chip tone="violet">Plan r1</Chip></span></Link>
          <div className="m" style={{ padding: "10px 12px", color: "var(--muted)" }}>Plans approved this week: 4 (1 by policy)</div>
        </div></Box>}
        <Box title="Running now" right={run.done ? "0" : "1"}><div className="list">
          {run.done ? <div className="m" style={{ color: "var(--muted)" }}>Nothing running. ci #318 failed 1 Job.</div> :
            <Link to={`${repoBase}/runs/318`} data-row=""><StatusIcon s="run" /><div><div className="t">ci #318</div><div className="m">agent/scout/42-retry-backoff</div></div><span className="end">2m 41s</span></Link>}
          <div style={{ padding: "10px 12px" }}><div className="hint">Last 20 Runs on main</div><div className="spark" style={{ marginTop: 6 }} aria-label="Last 20 Runs on main: 19 passed, 1 failed">{SPARK.map((h, i) => <i key={i} className={i === 7 ? "f" : ""} style={{ height: h }} />)}</div></div>
        </div></Box>
      </div>
      <div className="grid2" style={{ marginTop: 18 }}>
        <Box title={agents ? "Assigned to you and your Agents" : "Assigned to you"}><div className="list">
          {ISSUES.slice(0, 4).map((i) => (
            <Link key={i.n} to={`${repoBase}/issues/${i.n}`} data-row=""><StatusIcon s="open" /><div style={{ minWidth: 0 }}><div className="t">{i.t}</div><div className="m">atlas-api #{i.n}, opened {i.age}</div></div>
              <span className="end">{i.l.map((l) => <Label key={l} name={l} />)}{i.as && (agents || !person(i.as)?.agent) && <Avatar who={i.as} sm />}</span></Link>
          ))}
        </div></Box>
        {agents && <Box title="Agent activity"><div className="list" style={{ fontSize: 12.5 }}>
          <div><Avatar who="scout" sm /><span><b>scout</b> pushed 2 commits to <code>agent/scout/42-retry-backoff</code></span><span className="end">6m</span></div>
          <div><Avatar who="scout" sm /><span><b>scout</b> attached a Trajectory to #57</span><span className="end">7m</span></div>
          <div><Avatar who="fixer" sm /><span><b>fixer</b> proposed Plan r1 on #51</span><span className="end">48m</span></div>
          <div><Avatar who="warden" sm /><span><b>warden</b> was paused by the runaway guard</span><span className="end"><Chip tone="err">paused</Chip></span></div>
          <div><Avatar who="scout" sm /><span>push refused: <code>policy.path.protected</code> on <code>Dockerfile</code></span><span className="end">2h</span></div>
        </div></Box>}
      </div>
    </div>
  );
}
