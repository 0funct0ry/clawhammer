import { useEffect, useState } from "react";
import { Avatar } from "../components/ui/Avatar";
import { Button } from "../components/ui/Button";
import { Card, } from "../components/ui/Card";
import { CardContent } from "../components/ui/CardContent";
import { CardHeader } from "../components/ui/CardHeader";
import { CardTitle } from "../components/ui/CardTitle";
import { EmptyState } from "../components/ui/EmptyState";
import { api } from "../lib/api";
import { ago } from "../lib/browse";
import { FEED_VERB, type FeedItem, type FeedPage } from "../lib/shell";
import { Link } from "../router/Link";

const target = (i: FeedItem) => {
  const repo = `/${i.owner}/${i.repo}`;
  if (i.type === "repo.created" || i.type === "push") return repo;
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
  const shown = mine ? items.filter((i) => i.actor === me) : items;
  return (
    <Card>
      <CardHeader><CardTitle>Activity</CardTitle></CardHeader>
      <CardContent className="p-0">
        {failed && <p role="alert" className="p-4 text-destructive">Could not load activity.</p>}
        {!failed && !loading && shown.length === 0 && <EmptyState icon="activity" title="No activity yet" description="Pushes, Issues, Pull Requests and reviews in your Repositories show up here." />}
        <ul className="m-0 list-none p-0">
          {shown.map((i) => (
            <li key={i.id} className="flex items-start gap-3 border-b border-border-subtle px-4 py-3 last:border-0">
              <Avatar name={i.actor} />
              <div className="min-w-0 flex-1">
                <div><b>{i.actor}</b> {FEED_VERB[i.type]} <Link to={target(i)}>{i.owner}/{i.repo}{i.number ? `#${i.number}` : ""}</Link></div>
                {(i.title || i.ref) && <div className="truncate text-muted-foreground">{i.title ?? i.ref}</div>}
              </div>
              <time className="flex-none text-xs text-subtle" dateTime={i.created_at}>{ago(i.created_at)}</time>
            </li>
          ))}
        </ul>
        {loading && <p role="status" className="p-4 text-muted-foreground">Loading…</p>}
        {next && !loading && <div className="p-3 text-center"><Button variant="outline" size="sm" onClick={() => void load(next)}>Load more</Button></div>}
      </CardContent>
    </Card>
  );
}
