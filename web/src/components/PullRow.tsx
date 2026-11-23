import { Avatar } from "./Avatar";
import { Label } from "./Label";
import { RowCheck } from "./RowCheck";
import { ReviewStateChip } from "./ReviewStateChip";
import { StatusIcon } from "./StatusIcon";
import { ago } from "../lib/browse";
import type { Issue } from "../lib/issues";
import { pullPath, pullState } from "../lib/pulls";
import { Link } from "../router/Link";

/** One row of a Pull Request list: optional selection checkbox (see IssueRow), state icon, title, labels, "#N opened … by … <head> → <base>" and a comment count. `showRepo` prefixes owner/repo for cross-Repository lists. Rows carry `data-row` so j/k/o work. */
export function PullRow({ issue, showRepo, selected, onSelect }: { issue: Issue; showRepo?: boolean; selected?: boolean; onSelect?: (v: boolean) => void }) {
  const st = pullState(issue);
  const when = st === "merged" ? `merged ${ago(issue.pull?.merged_at ?? issue.updated_at)}` : issue.state === "closed" ? `closed ${ago(issue.closed_at ?? issue.updated_at)}` : `opened ${ago(issue.created_at)}`;
  return (
    <Link to={pullPath(issue.owner ?? "", issue.repo ?? "", issue.number)} data-row="" aria-selected={onSelect ? !!selected : undefined}
      onClick={(e) => { if (onSelect && (e.target as HTMLElement).closest("[data-select]")) { e.preventDefault(); onSelect(!selected); } }}>
      {onSelect && <RowCheck checked={!!selected} onToggle={() => onSelect(!selected)} label={`Select #${issue.number}`} />}
      <StatusIcon s={st === "draft" ? "draft" : st === "open" ? "pr" : "skip"} />
      <div style={{ minWidth: 0 }}>
        <div><span className="t">{issue.title}</span> {issue.labels.map((l) => <Label key={l.id} name={l.name} color={l.color} />)}</div>
        <div className="m">{showRepo && <>{issue.owner}/{issue.repo} </>}#{issue.number} {when} by {issue.author.slug}{issue.milestone && <> · ◎ {issue.milestone.title}</>}{issue.pull && <>, <code>{issue.pull.head_ref}</code> → <code>{issue.pull.base_ref}</code></>}</div>
      </div>
      <span className="end">{issue.pull?.review_decision && st !== "merged" && st !== "closed" ? <ReviewStateChip state={issue.pull.review_decision} /> : null}{issue.assignees.map((a) => <Avatar key={a.id} who={a.slug} sm />)}<span>💬 {issue.comment_count}</span></span>
    </Link>
  );
}
