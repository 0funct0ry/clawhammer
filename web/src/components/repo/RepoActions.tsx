import { Icon } from "../../icons/Icon";
import type { RepoSocial } from "../../lib/repos";
import { useUser } from "../../lib/session";
import { useNavigate } from "../../router/hooks";
import { Button } from "../ui/Button";
import { StarButton } from "./StarButton";
import { WatchMenu } from "./WatchMenu";

/**
 * The Watch · Star · Fork cluster of the Repository header. Fork opens the fork page (`/{owner}/{repo}/fork`); it is disabled for signed-out visitors. For a template Repository a "Use this template" button links to `/new/repo?template=owner/repo`.
 * Without loaded `social` data (older server) the cluster is omitted entirely.
 */
export function RepoActions({ owner, repo, social, template }: { owner: string; repo: string; social?: RepoSocial; template?: boolean }) {
  const user = useUser();
  const nav = useNavigate();
  if (!social) return null;
  return (
    <>
      {template && user && <Button size="sm" onClick={() => nav(`/new/repo?template=${encodeURIComponent(`${owner}/${repo}`).replace("%2F", "/")}`)}>Use this template</Button>}
      <WatchMenu owner={owner} repo={repo} watchers={social.watchers} mode={social.watching} signedIn={!!user} />
      <StarButton owner={owner} repo={repo} stars={social.stars} starred={social.starred} signedIn={!!user} />
      <Button variant="outline" size="sm" disabled={!user} title={user ? "Fork this Repository" : "Sign in to fork"} onClick={() => nav(`/${owner}/${repo}/fork`)}><Icon name="fork" size={14} /> Fork<span className="rounded-full bg-muted px-1.5 text-[11px] text-muted-foreground">{social.forks}</span></Button>
    </>
  );
}
