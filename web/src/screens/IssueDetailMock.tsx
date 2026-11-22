import { Avatar } from "../components/Avatar";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { Gauge } from "../components/Gauge";
import { Label } from "../components/Label";
import { StatusIcon } from "../components/StatusIcon";
import { Who } from "../components/Who";
import { toast } from "../components/toastBus";
import { useShowAgents } from "../lib/agentFeatures";
import { Comment } from "../parts/Comment";
import { Ev } from "../parts/Ev";
import { LeaseCard } from "../parts/LeaseCard";
import { PlanCard } from "../parts/PlanCard";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { ISSUES, person } from "../mock/data";

/** Issue page (mockup `V.issue`, #42): comment, timeline with Lease and Plan events*, Plan r2 card*, linked PR, comment composer, and the Lease (agents)/Assignees/Labels/Milestone/Development sidebar. */
export function IssueDetailMock({ owner, repo, n }: { owner: string; repo: string; n: number }) {
  const [agents] = useShowAgents();
  const i = ISSUES.find((x) => x.n === n) ?? ISSUES[0];
  const full = i.n === 42;
  const b = `/${owner}/${repo}`;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="issues" />
      <h1 className="h1">{i.t} <span className="num">#{i.n}</span></h1>
      <div className="row" style={{ margin: "8px 0 14px" }}><Chip tone="ok"><StatusIcon s="open" /> Open</Chip><span className="hint">{person(i.by)?.name} opened this {i.age}, {i.c} comments</span></div>
      <div className="grid2">
        <div>
          <Comment head={<><Who k={i.by} /><span className="hint">commented {i.age.replace(" ago", "")} ago</span></>}>
            {full ? <>With <code>MaxAttempts: 3</code> we only call <code>fn</code> twice. The loop starts at 1 and uses <code>&lt;</code>. Seen in production retries for the mailer. Should also define what <code>MaxAttempts: 0</code> means.</> : <>Details for #{i.n} live in the linked discussion.</>}
          </Comment>
          {full && <>
            <div className="tl">
              {agents && <Ev icon="🔒" color="var(--bronze)"><Who k="scout" /> claimed the Lease on this Issue for 30 m, purpose: <i>Fix retry backoff</i></Ev>}
              <Ev icon="👤"><Who k="daniel" /> assigned <Who k="scout" /></Ev>
              {agents && <>
                <Ev icon="◆" color="var(--violet)"><Who k="scout" /> proposed Plan r1</Ev>
                <Ev icon="↺" color="var(--bronze)"><Who k="sarah" /> requested changes on Plan r1: <i>“Also cover zero attempts, and keep the public API.”</i></Ev>
                <Ev icon="◆" color="var(--violet)"><Who k="scout" /> proposed Plan r2</Ev>
              </>}
            </div>
            {agents && <PlanCard />}
            <Ev icon={<StatusIcon s="pr" />} color="var(--ok)"><Who k="scout" /> linked Pull Request <Link to={`${b}/pulls/57`}>#57 Fix retry backoff off-by-one and cover zero attempts</Link></Ev>
          </>}
          <Comment head={<><Avatar who="daniel" sm /><b>Write a comment</b></>}>
            <textarea className="input" rows={3} placeholder="Markdown supported. ⌘Enter to comment." aria-label="Comment" onKeyDown={(e) => { if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) toast("Comment added"); }} />
            <div className="row" style={{ marginTop: 8, justifyContent: "flex-end" }}><Button onClick={() => toast("Closed as completed")}>Close as completed</Button><Button variant="pri" onClick={() => toast("Comment added")}>Comment</Button></div>
          </Comment>
        </div>
        <aside className="side">
          {agents && i.lease && <section><LeaseCard i={i.n === 51 ? 2 : 0} /></section>}
          <section><h5>Assignees</h5>{i.as ? <Who k={i.as} /> : <span className="hint">No one</span>}</section>
          <section><h5>Labels</h5>{i.l.map((l) => <span key={l}><Label name={l} /> </span>)}</section>
          <section><h5>Milestone</h5>v1.0 <Gauge value={68} max={100} /></section>
          <section><h5>Development</h5>{full ? <><Link to={`${b}/pulls/57`}>#57</Link> <StatusIcon s="run" /> <span className="hint">checks running</span></> : <span className="hint">No linked Pull Requests</span>}</section>
        </aside>
      </div>
    </div>
  );
}
