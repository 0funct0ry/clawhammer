import { Box } from "../components/Box";
import { IssueRow } from "../components/IssueRow";
import type { IssuePage } from "../lib/issues";
import { useApiGet } from "../lib/useApiGet";

/** Home panel "Assigned to you": your open Issues across Repositories (GET /search/issues?q=is:open assignee:@me), with an empty state. */
export function AssignedIssues({ title = "Assigned to you" }: { title?: string }) {
  const s = useApiGet<IssuePage>(`/search/issues?q=${encodeURIComponent("is:open assignee:@me")}&limit=6`);
  return (
    <Box title={title} right={s.data?.issues.length ?? 0}>
      <div className="list">
        {s.data?.issues.map((i) => <IssueRow key={i.id} issue={i} showRepo />)}
        {s.data && s.data.issues.length === 0 && <div className="empty">Nothing is assigned to you.</div>}
        {s.loading && <p className="sub" role="status" style={{ padding: 12 }}>Loading…</p>}
      </div>
    </Box>
  );
}
