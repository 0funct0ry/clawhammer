import { useState } from "react";
import { Icon } from "../../icons/Icon";
import { ago, repoBase } from "../../lib/browse";
import { releaseState, tagWeb, type ReleaseJson } from "../../lib/releases";
import { Link } from "../../router/Link";
import { Badge } from "../ui/Badge";
import { Card } from "../ui/Card";
import { ReleaseAssets } from "./ReleaseAssets";
import { ReleaseNotes } from "./ReleaseNotes";

const variant = { draft: "warning", "pre-release": "info", latest: "success", published: "outline" } as const;

/**
 * One Release in the list: tag link, state badge (Draft, Pre-release, Latest), title, author and date, the notes and a
 * collapsible Assets section. `canWrite` adds an Edit link. `ReleaseNotes` renders the stored notes.
 */
export function ReleaseCard({ owner, repo, release, canWrite }: { owner: string; repo: string; release: ReleaseJson; canWrite: boolean }) {
  const [open, setOpen] = useState(false);
  const base = repoBase(owner, repo);
  const state = releaseState(release);
  const n = release.assets.length + 2;
  return (
    <Card className="mb-4 p-4">
      <div className="flex flex-wrap items-center gap-2">
        <Icon name="tag" size={14} />
        <Link to={`${base}/releases/tag/${tagWeb(release.tag)}`} className="font-mono text-base font-semibold">{release.tag}</Link>
        {state !== "published" && <Badge variant={variant[state]}>{state === "pre-release" ? "Pre-release" : state[0].toUpperCase() + state.slice(1)}</Badge>}
        {release.tag_moved && <Badge variant="warning">tag moved</Badge>}
        <span className="flex-1 text-muted-foreground">{release.title}</span>
        <span className="text-muted-foreground">{release.author.slug} · {ago(release.published_at ?? release.created_at)}</span>
        {canWrite && <Link to={`${base}/releases/edit/${tagWeb(release.tag)}`} className="text-[13px]">Edit</Link>}
      </div>
      {release.notes && <div className="mt-3"><ReleaseNotes text={release.notes} owner={owner} repo={repo} /></div>}
      <button type="button" aria-expanded={open} onClick={() => setOpen((v) => !v)} className="mt-3 flex cursor-pointer items-center gap-1 border-0 bg-transparent p-0 text-[13px] font-semibold">
        <Icon name={open ? "chevDown" : "chevRight"} size={14} /> Assets <Badge variant="secondary">{n}</Badge>
      </button>
      {open && <div className="mt-2 rounded-md border border-border"><ReleaseAssets release={release} /></div>}
    </Card>
  );
}
