import { useState } from "react";
import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { Input } from "../components/Input";
import { Kbd } from "../components/Kbd";
import { Label } from "../components/Label";
import { Menu } from "../components/Menu";
import { StatusIcon } from "../components/StatusIcon";
import { toast } from "../components/toastBus";
import { useShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { ISSUES, LBL, person } from "../mock/data";

/** Issue list (mockup `V.issues`): query box, Labels/Assignee/Lease* menus, New Issue, then rows with labels, Lease and Plan chips*, assignee and comment count. j/k/o move and open. */
export function IssueListMock({ owner, repo }: { owner: string; repo: string }) {
  const [agents] = useShowAgents();
  const [q, setQ] = useState("is:open sort:updated ");
  const label = /label:(\S+)/.exec(q)?.[1];
  const leased = /lease:held/.test(q);
  const text = q.replace(/\b\w+:\S+/g, "").trim().toLowerCase();
  const shown = ISSUES.filter((i) => (!label || i.l.includes(label)) && (!leased || i.lease) && (!text || i.t.toLowerCase().includes(text)));
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="issues" />
      <div className="row" style={{ marginBottom: 10 }}>
        <Input style={{ maxWidth: 520 }} aria-label="Filter Issues" value={q} onChange={(e) => setQ(e.target.value)} />
        <Menu label="Labels" trigger="Labels" items={Object.keys(LBL).map((l) => ({ id: l, label: <Label name={l} />, onSelect: () => setQ(`is:open label:${l} `) }))} />
        <Menu label="Assignee" trigger="Assignee" items={["daniel", "tom", "emily", "scout", "fixer"].map((a) => ({ id: a, label: <><Avatar who={a} sm />{person(a)?.name}</>, onSelect: () => toast(`assignee:${a}`) }))} />
        {agents && <Button onClick={() => setQ("is:open lease:held ")}>Lease</Button>}
        <span style={{ flex: 1 }} />
        <Button variant="pri" onClick={() => toast("New Issue: title, body, labels")}>New Issue<Kbd style={{ background: "transparent", color: "#fff", borderColor: "#ffffff66" }}>c</Kbd></Button>
      </div>
      <Box plain title={<><b>14 open</b><span className="hint">22 closed</span></>} right="j / k to move, o to open, x to select">
        <div className="list" id="ilist">
          {shown.map((i) => (
            <Link key={i.n} to={`/${owner}/${repo}/issues/${i.n}`} data-row="">
              <StatusIcon s="open" />
              <div style={{ minWidth: 0 }}><div><span className="t">{i.t}</span> {i.l.map((l) => <Label key={l} name={l} />)}</div><div className="m">#{i.n} opened {i.age} by {person(i.by)?.name}</div></div>
              <span className="end">
                {agents && i.lease && <Chip tone="bronze">leased by {i.lease}</Chip>}
                {agents && i.plan && <Chip tone="violet">Plan {i.plan}</Chip>}
                {i.as && (agents || !person(i.as)?.agent) && <Avatar who={i.as} sm />}<span>💬 {i.c}</span>
              </span>
            </Link>
          ))}
          {shown.length === 0 && <div className="empty">No Issues match <code>{q.trim()}</code>. Clear the filter or try <code>is:open</code>.</div>}
        </div>
      </Box>
    </div>
  );
}
