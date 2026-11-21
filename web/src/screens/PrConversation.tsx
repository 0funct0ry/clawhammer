import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { Label } from "../components/Label";
import { StatusIcon } from "../components/StatusIcon";
import { Who } from "../components/Who";
import { toast } from "../components/toastBus";
import { useShowAgents } from "../lib/agentFeatures";
import { Comment } from "../parts/Comment";
import { Ev } from "../parts/Ev";
import { Link } from "../router/Link";
import { runStore } from "../lib/runStream";
import { repoBase } from "../mock/data";

/** PR Conversation tab (mockup `prTab('conversation')`): description, events, the merge box listing each requirement, and the Reviewers/Code owners/Labels/Plan* sidebar. */
export function PrConversation() {
  const [agents] = useShowAgents();
  const run = runStore.use();
  return (
    <div className="grid2">
      <div>
        <Comment head={<><Who k="scout" /><span className="hint">opened this 40 min ago</span>{agents && <Chip tone="violet" style={{ marginLeft: "auto" }}>Authored with scout (claude-code)</Chip>}</>}>
          Fixes <Link to={`${repoBase}/issues/42`}>#42</Link>. Implements Plan r2: counts attempts from 0, treats <code>MaxAttempts</code> ≤ 1 as a single call, and adds a table test (written first, failed on main). Trajectory attached.
        </Comment>
        <Ev icon={<StatusIcon s="ok" />}><Who k="scout" /> pushed 2 commits{agents ? ", all within Plan r2 scope" : ""}</Ev>
        <Ev icon="💬"><Who k="sarah" /> commented on <code>backoff.go</code> with a suggestion</Ev>
        <Ev icon={<StatusIcon s="err" />}>ci / test (go 1.22) failed: <code>undefined: slices.Repeat</code> <Link to={`${repoBase}/runs/318/jobs/test-1.22`}>details</Link></Ev>
        <div className="merge">
          <div className="rq"><StatusIcon s="err" /><span>Required check <b>ci / test (go 1.22)</b> failed</span></div>
          <div className="rq"><StatusIcon s={run.done ? "ok" : "run"} /><span>Required check <b>ci / test (go 1.23)</b> {run.done ? "passed" : "is running"}</span></div>
          <div className="rq"><StatusIcon s="err" /><span>Needs 1 approving review from a User. <span className="hint">This Pull Request is agent-authored.</span></span></div>
          {agents && <>
            <div className="rq"><StatusIcon s="ok" /><span>Plan r2 approved, all changes within its scope</span></div>
            <div className="rq"><StatusIcon s="ok" /><span>Lease on #42 held by the author</span></div>
          </>}
          <div className="rq"><StatusIcon s="ok" /><span>No conflicts with <code>main</code></span></div>
          <div className="ft"><Button variant="ok" disabled>Squash and merge</Button><Button onClick={() => toast("Auto-merge enabled: squash when checks pass")}>Merge when checks pass</Button><span className="hint">Strategies allowed: squash, rebase</span></div>
        </div>
      </div>
      <aside className="side">
        <section><h5>Reviewers</h5><Who k="sarah" /> <Chip tone="bronze">commented</Chip><div style={{ marginTop: 6 }}><Who k="daniel" /> <Chip>requested</Chip></div></section>
        <section><h5>Code owners</h5>@northwind/backend</section>
        <section><h5>Labels</h5><Label name="bug" /></section>
        {agents && <section><h5>Plan</h5><Link to={`${repoBase}/issues/42`}>Plan r2 on #42</Link> <Chip tone="ok">approved</Chip></section>}
      </aside>
    </div>
  );
}
