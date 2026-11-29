import { Avatar } from "./Avatar";
import { Label } from "./Label";
import { RowCheck } from "./RowCheck";
import { StatusIcon } from "./StatusIcon";
import { CommitStatusIcon } from "./pipeline/CommitStatusIcon";
import { ago } from "../lib/browse";
import type { Issue } from "../lib/issues";
import { Link } from "../router/Link";

/**
 * One row of an Issue list: optional selection checkbox, state icon, title, labels and "#N opened … by … · milestone", then assignees and comment count.
 * `showRepo` prefixes owner/repo for cross-Repository lists. When `onSelect` is given the row shows a checkbox; clicking it (or pressing `x` on the row) selects instead of navigating.
 * Rows carry `data-row` so j/k/o work.
 */
export function IssueRow({ issue, showRepo, selected, onSelect }: { issue: Issue; showRepo?: boolean; selected?: boolean; onSelect?: (v: boolean) => void }) {
  const href = `/${issue.owner}/${issue.repo}/issues/${issue.number}`;
  return (
    <Link to={href} data-row="" data-selected={onSelect ? !!selected : undefined}
      onClick={(e) => { if (onSelect && (e.target as HTMLElement).closest("[data-select]")) { e.preventDefault(); onSelect(!selected); } }}>
      {onSelect && <RowCheck checked={!!selected} onToggle={() => onSelect(!selected)} label={`Select #${issue.number}`} />}
      <StatusIcon s={issue.state === "open" ? "open" : "skip"} />
      <div style={{ minWidth: 0 }}>
        <div><span className="t">{issue.title}</span> {issue.labels.map((l) => <Label key={l.id} name={l.name} color={l.color} />)}</div>
        <div className="m">{showRepo && <>{issue.owner}/{issue.repo} </>}#{issue.number} {issue.state === "open" ? "opened" : "closed"} {ago(issue.state === "open" ? issue.created_at : issue.closed_at ?? issue.updated_at)} by {issue.author.slug}{issue.milestone && <> · ◎ {issue.milestone.title}</>}{issue.locked && <> · 🔒</>}</div>
      </div>
      <span className="end">{issue.pull?.check_state && <CommitStatusIcon state={issue.pull.check_state} title={`Checks: ${issue.pull.check_state}`} />}{issue.assignees.map((a) => <Avatar key={a.id} who={a.slug} sm />)}<span>💬 {issue.comment_count}</span></span>
    </Link>
  );
}
