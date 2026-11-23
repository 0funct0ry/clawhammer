import { ago, repoApi, short, type CommitsDoc } from "../../lib/browse";
import { useApiGet } from "../../lib/useApiGet";
import { Link } from "../../router/Link";
import { Avatar } from "../Avatar";
import { Card } from "../ui/Card";

/**
 * Latest-commit card above a file: the newest commit that touched `path` at `commit` (author, subject, short SHA, age) with a History
 * link. Renders nothing while loading or when no commit is found.
 */
export function FileCommitCard({ owner, repo, base, commit, path }: { owner: string; repo: string; base: string; commit: string; path: string }) {
  const s = useApiGet<CommitsDoc>(`${repoApi(owner, repo)}/commits?ref=${encodeURIComponent(commit)}&path=${encodeURIComponent(path)}&limit=1`);
  const c = s.data?.items[0];
  if (!c) return null;
  return (
    <Card className="mb-3 flex items-center gap-3 px-4 py-2.5 text-[13px]">
      <Avatar who={c.author.name} sm /><b>{c.author.name}</b>
      <Link to={`${base}/commit/${c.sha}`} className="min-w-0 flex-1 truncate text-foreground no-underline hover:underline">{c.subject}</Link>
      <Link to={`${base}/commit/${c.sha}`} className="font-mono">{short(c.sha)}</Link>
      <span className="text-muted-foreground">{ago(c.author.when)}</span>
      <Link to={`${base}/commits/${commit}?path=${encodeURIComponent(path)}`}>History</Link>
    </Card>
  );
}
