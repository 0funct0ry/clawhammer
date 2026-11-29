import { Icon } from "../../icons/Icon";
import { ago, short, type CommitDoc } from "../../lib/browse";
import { Avatar } from "../Avatar";
import { LaneGraph } from "../LaneGraph";
import { VerifiedBadge } from "../VerifiedBadge";
import { CommitStatusIcon } from "../pipeline/CommitStatusIcon";
import { toast } from "../toastBus";
import { Link } from "../../router/Link";

/**
 * One row of the commit list: lane graph (unfiltered history only), avatar, subject linking to the commit, author (or "Generated-by"
 * agent attribution) with age, the Verified badge, a copy-SHA button and a "browse at this commit" link into the tree.
 */
export function CommitRow({ base, commit: c }: { base: string; commit: CommitDoc }) {
  const gen = c.trailers?.find((t) => t.key.toLowerCase() === "generated-by");
  const copy = () => navigator.clipboard?.writeText(c.sha).then(() => toast("Copied commit SHA"), () => toast("Could not copy", "error"));
  return (
    <li className="flex items-center gap-3 border-b border-border-subtle px-4 py-2.5 last:border-0">
      {c.graph && <LaneGraph graph={c.graph} agent={!!gen} />}
      <Avatar who={gen ? gen.value : c.author.name} name={c.author.name} sm agent={!!gen} />
      <div className="min-w-0 flex-1">
        <Link to={`${base}/commit/${c.sha}`} className="block truncate font-semibold text-foreground no-underline hover:underline">{c.subject}</Link>
        <span className="text-xs text-muted-foreground">{c.author.name} committed {ago(c.author.when)}{gen && <> · Generated-by {gen.value}</>}</span>
      </div>
      <CommitStatusIcon state={c.status} to={`${base}/commit/${c.sha}`} />
      <VerifiedBadge state={c.verification} />
      <button type="button" onClick={copy} aria-label={`Copy SHA ${short(c.sha)}`} className="inline-flex cursor-pointer items-center gap-1 rounded-md border border-input px-1.5 py-0.5 font-mono text-xs hover:bg-accent">{short(c.sha)}<Icon name="copy" size={12} /></button>
      <Link to={`${base}/tree/${c.sha}`} aria-label={`Browse files at ${short(c.sha)}`} title="Browse files at this commit" className="text-muted-foreground"><Icon name="code" size={14} /></Link>
    </li>
  );
}
