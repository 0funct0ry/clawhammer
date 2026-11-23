import { Box } from "../components/Box";
import { PullRow } from "../components/PullRow";
import type { IssuePage } from "../lib/issues";
import { useApiGet } from "../lib/useApiGet";

/** Home panel "My PRs": your open Pull Requests across Repositories (GET /search/issues?q=is:pr is:open author:@me), with an empty state. */
export function MyPulls({ title = "My Pull Requests" }: { title?: string }) {
  const s = useApiGet<IssuePage>(`/search/issues?q=${encodeURIComponent("is:pr is:open author:@me")}&limit=6`);
  return (
    <Box title={title} right={s.data?.issues.length ?? 0}>
      <div className="list">
        {s.data?.issues.map((i) => <PullRow key={i.id} issue={i} showRepo />)}
        {s.data && s.data.issues.length === 0 && <div className="empty">You have no open Pull Requests.</div>}
        {s.loading && <p className="sub" role="status" style={{ padding: 12 }}>Loading…</p>}
      </div>
    </Box>
  );
}
