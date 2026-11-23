import { useEffect, useState, type ReactNode } from "react";
import { Avatar } from "./Avatar";
import { AssigneeMenu } from "./AssigneeMenu";
import { Label } from "./Label";
import { LabelMenu } from "./LabelMenu";
import { Menu } from "./Menu";
import { api } from "../lib/api";
import { issuesApi, type Issue, type IssueLabel, type Milestone, type Person } from "../lib/issues";

/**
 * Right-hand column of the Issue page: Assignees, Labels and Milestone, each with a menu to change it
 * (`extra` sections, such as Reviewers on a Pull Request, come first; `onPatch` sends the change to the API; the server decides whether the viewer may). Read-only for signed-out viewers.
 */
export function IssueSidebar({ issue, owner, repo, signedIn, onPatch, extra }: { issue: Issue; owner: string; repo: string; signedIn: boolean; onPatch: (p: Record<string, unknown>) => void; extra?: ReactNode }) {
  const [labels, setLabels] = useState<IssueLabel[]>([]);
  const [milestones, setMilestones] = useState<Milestone[]>([]);
  const [people, setPeople] = useState<Person[]>([]);
  useEffect(() => {
    if (!signedIn) return;
    api<{ labels: IssueLabel[] }>("GET", `${issuesApi(owner, repo)}/labels`).then((r) => setLabels(r.labels)).catch(() => {});
    api<{ milestones: Milestone[] }>("GET", `${issuesApi(owner, repo)}/milestones`).then((r) => setMilestones(r.milestones)).catch(() => {});
    api<{ principals: Person[] }>("GET", "/mentionables?prefix=").then((r) => setPeople(r.principals)).catch(() => {});
  }, [owner, repo, signedIn]);
  const names = issue.labels.map((l) => l.name);
  const slugs = issue.assignees.map((a) => a.slug);
  const toggle = (list: string[], v: string) => (list.includes(v) ? list.filter((x) => x !== v) : [...list, v]);
  return (
    <aside className="side">
      {extra}
      <section><h5>Assignees</h5>
        {issue.assignees.length ? issue.assignees.map((a) => <div key={a.id}><Avatar who={a.slug} sm /> {a.slug}</div>) : <span className="hint">No one</span>}
        {signedIn && <div style={{ marginTop: 6 }}><AssigneeMenu people={people} selected={slugs} onToggle={(s) => onPatch({ assignees: toggle(slugs, s) })} label="Edit assignees" /></div>}
      </section>
      <section><h5>Labels</h5>
        {issue.labels.length ? issue.labels.map((l) => <span key={l.id}><Label name={l.name} color={l.color} /> </span>) : <span className="hint">None yet</span>}
        {signedIn && <div style={{ marginTop: 6 }}><LabelMenu labels={labels} selected={names} onToggle={(n) => onPatch({ labels: toggle(names, n) })} label="Edit labels" /></div>}
      </section>
      <section><h5>Milestone</h5>
        {issue.milestone ? issue.milestone.title : <span className="hint">No milestone</span>}
        {signedIn && <div style={{ marginTop: 6 }}><Menu label="Edit milestone" trigger="Edit milestone" items={[{ id: "none", label: "No milestone", onSelect: () => onPatch({ milestone: "" }) }, ...milestones.map((m) => ({ id: m.id, label: m.title, onSelect: () => onPatch({ milestone: m.title }) }))]} /></div>}
      </section>
    </aside>
  );
}
