import { useEffect, useState } from "react";
import { useLiveRev } from "../lib/useLiveRev";
import { Avatar } from "../components/ui/Avatar";
import { Button } from "../components/ui/Button";
import { Card, } from "../components/ui/Card";
import { CardContent } from "../components/ui/CardContent";
import { CardHeader } from "../components/ui/CardHeader";
import { CardTitle } from "../components/ui/CardTitle";
import { EmptyState } from "../components/ui/EmptyState";
import { Icon, type IconName } from "../icons/Icon";
import { api } from "../lib/api";
import { ago } from "../lib/browse";
import { FEED_VERB, type FeedItem, type FeedPage } from "../lib/shell";
import { Link } from "../router/Link";

const ICON: Record<FeedItem["type"], IconName> = { push: "commit", "issue.opened": "issue", "issue.closed": "issueClosed", "pull.opened": "pr", "pull.merged": "merge", "review.submitted": "eye", "repo.created": "repo", "release.published": "tag" };

const target = (i: FeedItem) => {
  const repo = `/${i.owner}/${i.repo}`;
  if (i.type === "repo.created" || i.type === "push") return repo;
  if (i.type === "release.published") return i.ref ? `${repo}/releases/tag/${i.ref.split("/").map(encodeURIComponent).join("/")}` : `${repo}/releases`;
  const kind = i.type.startsWith("issue") ? "issues" : "pulls";
  return i.number ? `${repo}/${kind}/${i.number}` : repo;
};

/** Dashboard activity feed (GET /feed?context=): who did what and where, newest first, with "Load more" paging by cursor. `mine` keeps only your own actions. Shows a real empty state when nothing happened yet. */
export function ActivityFeed({ context, mine, me }: { context: string; mine: boolean; me: string }) {
  const [items, setItems] = useState<FeedItem[]>([]);
  const [next, setNext] = useState("");
  const [loading, setLoading] = useState(true);
  const [failed, setFailed] = useState(false);
  const load = (cursor: string) => {
    setLoading(true); setFailed(false);
    return api<FeedPage>("GET", `/feed?context=${encodeURIComponent(context)}&limit=20${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`)
      .then((p) => { setItems((cur) => (cursor ? [...cur, ...p.items] : p.items)); setNext(p.next_cursor); })
      .catch(() => setFailed(true)).finally(() => setLoading(false));
  };
  useEffect(() => { setItems([]); void load(""); }, [context]); // eslint-disable-line react-hooks/exhaustive-deps
  const liveRev = useLiveRev({ types: ["push", "issue.*", "pull.*", "review.*", "comment.*", "repo.*", "tag.*"] });
  useEffect(() => { if (liveRev > 0) void load(""); }, [liveRev]); // eslint-disable-line react-hooks/exhaustive-deps
  const shown = mine ? items.filter((i) => i.actor === me) : items;
  return (
    <Card>
      <CardHeader><CardTitle>Activity</CardTitle><Link to={`/${me}`} className="ml-auto text-xs text-muted-foreground hover:text-foreground hover:no-underline">View all</Link></CardHeader>
      <CardContent className="p-0!">
        {failed && <p role="alert" className="p-4 text-destructive">Could not load activity.</p>}
        {!failed && !loading && shown.length === 0 && <EmptyState icon="activity" title="No activity yet" description="Pushes, Issues, Pull Requests and reviews in your Repositories show up here." />}
        <ul className="m-0 list-none p-0">
          {shown.map((i) => (
            <li key={i.id} className="flex items-start gap-3 border-b border-border-subtle px-4 py-3 last:border-0">
              <Avatar name={i.actor} size="lg" />
              <div className="min-w-0 flex-1">
                <div><b>{i.actor}</b> <span className="text-muted-foreground">{FEED_VERB[i.type]}</span> <Link to={target(i)} className="hover:underline">{i.owner}/{i.repo}{i.number ? `#${i.number}` : ""}</Link>{i.title && <span> {i.title}</span>}</div>
                <div className="mt-0.5 flex items-center gap-1 text-xs text-muted-foreground"><Icon name={ICON[i.type]} size={12} /><time dateTime={i.created_at}>{ago(i.created_at)}</time>{i.ref && <> · <code className="font-mono">{i.ref}</code></>}</div>
              </div>
            </li>
          ))}
        </ul>
        {loading && <p role="status" className="p-4 text-muted-foreground">Loading…</p>}
        {next && !loading && <div className="p-3 text-center"><Button variant="outline" size="sm" onClick={() => void load(next)}>Load more</Button></div>}
      </CardContent>
    </Card>
  );
}
