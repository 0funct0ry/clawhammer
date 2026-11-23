import { useEffect, useState, type ReactNode } from "react";
import { Avatar } from "./Avatar";
import { Label } from "./Label";
import { SidebarSection } from "./SidebarSection";
import { MultiCombobox } from "./ui/MultiCombobox";
import { Progress } from "./ui/Progress";
import { api } from "../lib/api";
import { issuesApi, type Issue, type IssueLabel, type Milestone, type Person } from "../lib/issues";

/** The three values a sidebar edits: label names, assignee slugs and a Milestone title ("" = none). */
export interface SidebarValue { labels: string[]; assignees: string[]; milestone: string }

/**
 * Right-hand column of the Issue, Pull Request and New Issue pages, in Gitea order: `extra` (Reviewers on a Pull Request), Assignees, Labels,
 * Milestone, optional Development, then `children` (Notifications, participants, admin actions).
 * Each section has a gear that opens a searchable picker (MultiCombobox in a Popover) for signed-in users.
 * Pass an `issue` plus `onPatch` for an existing thread (a change is sent as `{labels}`, `{assignees}` or `{milestone}`), or `value` + `onChange` while creating.
 * The server decides whether the viewer may change anything.
 */
export function IssueSidebar({ issue, value, onChange, onPatch, owner, repo, signedIn, extra, creating, children }: {
  issue?: Issue; value?: SidebarValue; onChange?: (p: Partial<SidebarValue>) => void; onPatch?: (p: Record<string, unknown>) => void;
  owner: string; repo: string; signedIn: boolean; extra?: ReactNode; creating?: boolean; children?: ReactNode;
}) {
  const [labels, setLabels] = useState<IssueLabel[]>([]);
  const [milestones, setMilestones] = useState<Milestone[]>([]);
  const [people, setPeople] = useState<Person[]>([]);
  useEffect(() => {
    if (!signedIn) return;
    api<{ labels: IssueLabel[] }>("GET", `${issuesApi(owner, repo)}/labels`).then((r) => setLabels(r.labels)).catch(() => {});
    api<{ milestones: Milestone[] }>("GET", `${issuesApi(owner, repo)}/milestones`).then((r) => setMilestones(r.milestones)).catch(() => {});
    api<{ principals: Person[] }>("GET", "/mentionables?prefix=").then((r) => setPeople(r.principals)).catch(() => {});
  }, [owner, repo, signedIn]);
  const v: SidebarValue = value ?? { labels: issue?.labels.map((l) => l.name) ?? [], assignees: issue?.assignees.map((a) => a.slug) ?? [], milestone: issue?.milestone?.title ?? "" };
  const change = (p: Partial<SidebarValue>) => (onChange ? onChange(p) : onPatch?.(p));
  const chosenLabels = issue ? issue.labels : labels.filter((l) => v.labels.includes(l.name));
  const ms = issue?.milestone ?? milestones.find((m) => m.title === v.milestone) ?? null;
  const total = ms ? ms.open_issues + ms.closed_issues : 0;
  return (
    <aside className="side">
      {extra}
      <SidebarSection title="Assignees" picker={signedIn && <MultiCombobox label="Assignees" selected={v.assignees} onChange={(a) => change({ assignees: a })}
        options={people.map((p) => ({ value: p.slug, label: p.slug, node: <><Avatar who={p.slug} sm /> {p.slug}</> }))} />}>
        {v.assignees.length ? v.assignees.map((a) => <div key={a}><Avatar who={a} sm /> {a}</div>) : <span className="text-muted-foreground">No one</span>}
      </SidebarSection>
      <SidebarSection title="Labels" picker={signedIn && <MultiCombobox label="Labels" selected={v.labels} onChange={(l) => change({ labels: l })}
        options={labels.map((l) => ({ value: l.name, label: l.name, node: <Label name={l.name} color={l.color} /> }))} />}>
        {chosenLabels.length ? chosenLabels.map((l) => <span key={l.name}><Label name={l.name} color={l.color} /> </span>) : <span className="text-muted-foreground">None yet</span>}
      </SidebarSection>
      <SidebarSection title="Milestone" picker={signedIn && <MultiCombobox label="Milestone" single selected={v.milestone ? [v.milestone] : []} onChange={(m) => change({ milestone: m[0] ?? "" })}
        options={milestones.filter((m) => m.state === "open" || m.title === v.milestone).map((m) => ({ value: m.title, label: m.title }))} />}>
        {v.milestone ? <div className="grid gap-1"><b>{v.milestone}</b>{ms && <Progress value={total ? Math.round((ms.closed_issues / total) * 100) : 0} label={`${v.milestone} progress`} />}</div> : <span className="text-muted-foreground">No milestone</span>}
      </SidebarSection>
      {!creating && issue?.kind === "issue" && (
        <SidebarSection title="Development"><span className="text-muted-foreground">No linked Pull Requests. Mention this Issue with “Fixes #{issue.number}” in a Pull Request.</span></SidebarSection>
      )}
      {children}
    </aside>
  );
}
