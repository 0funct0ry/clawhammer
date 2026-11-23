import { useState } from "react";
import { Icon } from "../../icons/Icon";
import { humanSize } from "../../lib/browse";
import type { Repo, RepoSocial } from "../../lib/repos";
import { Link } from "../../router/Link";
import { Badge } from "../ui/Badge";
import { EditRepoDetailsDialog, type RepoDetails } from "./EditRepoDetailsDialog";
import { LanguagesBar, type LangStat } from "./LanguagesBar";

/**
 * About section of the Code sidebar: description, website, topics, stars / watchers / forks, size and the Languages bar. The gear
 * (`canEdit`, shown to signed-in users; the server enforces admin rights) opens "Edit repository details". Edits update the
 * card in place.
 */
export function AboutCard({ repo, social, languages, canEdit }: { repo: Repo; social?: RepoSocial; languages: LangStat[]; canEdit: boolean }) {
  const [d, setD] = useState<RepoDetails>({ description: repo.description, website: social?.website ?? "", topics: social?.topics ?? [] });
  const [editing, setEditing] = useState(false);
  return (
    <section aria-label="About" className="grid gap-3 text-[13px]">
      <div className="flex items-center"><h5 className="m-0 flex-1 text-xs font-semibold text-muted-foreground">About</h5>
        {canEdit && <button type="button" aria-label="Edit repository details" onClick={() => setEditing(true)} className="cursor-pointer rounded-md p-1 text-muted-foreground hover:bg-accent"><Icon name="settings" size={14} /></button>}</div>
      <p className="m-0">{d.description || "No description."}</p>
      {d.website && <a href={d.website} rel="noopener noreferrer" className="flex items-center gap-1.5"><Icon name="link" size={14} />{d.website.replace(/^https?:\/\//, "")}</a>}
      {d.topics.length > 0 && <div className="flex flex-wrap gap-1.5">{d.topics.map((t) => <Link key={t} to={`/explore/repos?topic=${encodeURIComponent(t)}`} className="rounded-full bg-primary-soft px-2 py-0.5 text-[11px] font-semibold text-primary no-underline">{t}</Link>)}</div>}
      {social && (
        <ul className="m-0 grid list-none gap-1 p-0 text-muted-foreground">
          <li className="flex items-center gap-1.5"><Icon name="star" size={14} /><b className="text-foreground">{social.stars}</b> stars</li>
          <li className="flex items-center gap-1.5"><Icon name="eye" size={14} /><b className="text-foreground">{social.watchers}</b> watching</li>
          <li className="flex items-center gap-1.5"><Icon name="fork" size={14} /><b className="text-foreground">{social.forks}</b> forks</li>
        </ul>
      )}
      <div className="flex flex-wrap gap-1.5"><Badge variant="outline">{repo.visibility}</Badge><Badge variant="secondary">{humanSize(repo.size_bytes)}</Badge></div>
      {languages.length > 0 && <div><h5 className="m-0 mb-1.5 text-xs font-semibold text-muted-foreground">Languages</h5><LanguagesBar languages={languages} /></div>}
      {canEdit && <EditRepoDetailsDialog key={String(editing)} owner={repo.owner} repo={repo.name} initial={d} open={editing} onClose={() => setEditing(false)} onSaved={(v) => { setD(v); setEditing(false); }} />}
    </section>
  );
}
