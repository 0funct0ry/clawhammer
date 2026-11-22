import { Avatar } from "./Avatar";
import { Label } from "./Label";
import { StatusIcon } from "./StatusIcon";
import { ago } from "../lib/browse";
import type { Issue } from "../lib/issues";
import { Link } from "../router/Link";

/** One row of an Issue list: state icon, title, labels, "#N opened … by …", assignees and comment count. `showRepo` prefixes owner/repo for cross-Repository lists. Rows carry `data-row` so j/k/o work. */
export function IssueRow({ issue, showRepo }: { issue: Issue; showRepo?: boolean }) {
  const href = `/${issue.owner}/${issue.repo}/issues/${issue.number}`;
  return (
    <Link to={href} data-row="">
      <StatusIcon s={issue.state === "open" ? "open" : "skip"} />
      <div style={{ minWidth: 0 }}>
        <div><span className="t">{issue.title}</span> {issue.labels.map((l) => <Label key={l.id} name={l.name} color={l.color} />)}</div>
        <div className="m">{showRepo && <>{issue.owner}/{issue.repo} </>}#{issue.number} {issue.state === "open" ? "opened" : "closed"} {ago(issue.state === "open" ? issue.created_at : issue.closed_at ?? issue.updated_at)} by {issue.author.slug}</div>
      </div>
      <span className="end">{issue.assignees.map((a) => <Avatar key={a.id} who={a.slug} sm />)}<span>💬 {issue.comment_count}</span></span>
    </Link>
  );
}
