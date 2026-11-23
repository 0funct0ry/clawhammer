import { useEffect, useState } from "react";
import { api } from "../../lib/api";
import { issuesApi, type IssueLabel, type Milestone, type Person } from "../../lib/issues";
import { AssigneeMenu } from "../AssigneeMenu";
import { Label } from "../Label";
import { LabelMenu } from "../LabelMenu";
import { Menu } from "../Menu";

export interface PullPicks { reviewers: string[]; assignees: string[]; labels: string[]; milestone: string }

const toggle = (list: string[], v: string) => (list.includes(v) ? list.filter((x) => x !== v) : [...list, v]);

/**
 * Sidebar of the new Pull Request form: Reviewers, Assignees, Labels and Milestone pickers available at creation
 * time. Fully controlled through `value`/`onChange`; the choices are loaded from the Repository's labels, milestones
 * and mentionable people, and are applied by POST /pulls once the Pull Request is created.
 */
export function PullPickers({ owner, repo, value, onChange }: { owner: string; repo: string; value: PullPicks; onChange: (v: PullPicks) => void }) {
  const [labels, setLabels] = useState<IssueLabel[]>([]);
  const [milestones, setMilestones] = useState<Milestone[]>([]);
  const [people, setPeople] = useState<Person[]>([]);
  useEffect(() => {
    api<{ labels: IssueLabel[] }>("GET", `${issuesApi(owner, repo)}/labels`).then((r) => setLabels(r.labels)).catch(() => {});
    api<{ milestones: Milestone[] }>("GET", `${issuesApi(owner, repo)}/milestones`).then((r) => setMilestones(r.milestones)).catch(() => {});
    api<{ principals: Person[] }>("GET", "/mentionables?prefix=").then((r) => setPeople(r.principals)).catch(() => {});
  }, [owner, repo]);
  const set = (p: Partial<PullPicks>) => onChange({ ...value, ...p });
  const none = <span className="text-muted-foreground">None yet</span>;
  return (
    <aside aria-label="Pull Request details" className="grid content-start gap-4 text-[13px]">
      <section><h5 className="m-0 mb-1 text-xs font-semibold text-muted-foreground">Reviewers</h5>
        {value.reviewers.length ? value.reviewers.join(", ") : none}
        <div className="mt-1.5"><AssigneeMenu people={people} selected={value.reviewers} onToggle={(s) => set({ reviewers: toggle(value.reviewers, s) })} label="Request reviewers" /></div></section>
      <section><h5 className="m-0 mb-1 text-xs font-semibold text-muted-foreground">Assignees</h5>
        {value.assignees.length ? value.assignees.join(", ") : none}
        <div className="mt-1.5"><AssigneeMenu people={people} selected={value.assignees} onToggle={(s) => set({ assignees: toggle(value.assignees, s) })} label="Edit assignees" /></div></section>
      <section><h5 className="m-0 mb-1 text-xs font-semibold text-muted-foreground">Labels</h5>
        {value.labels.length ? labels.filter((l) => value.labels.includes(l.name)).map((l) => <span key={l.id}><Label name={l.name} color={l.color} /> </span>) : none}
        <div className="mt-1.5"><LabelMenu labels={labels} selected={value.labels} onToggle={(n) => set({ labels: toggle(value.labels, n) })} label="Edit labels" /></div></section>
      <section><h5 className="m-0 mb-1 text-xs font-semibold text-muted-foreground">Milestone</h5>
        {value.milestone || <span className="text-muted-foreground">No milestone</span>}
        <div className="mt-1.5"><Menu label="Edit milestone" trigger="Edit milestone" items={[{ id: "none", label: "No milestone", onSelect: () => set({ milestone: "" }) }, ...milestones.filter((m) => m.state === "open").map((m) => ({ id: m.id, label: m.title, onSelect: () => set({ milestone: m.title }) }))]} /></div></section>
    </aside>
  );
}
