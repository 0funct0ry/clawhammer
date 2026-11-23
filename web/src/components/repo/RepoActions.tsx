import { Icon } from "../../icons/Icon";
import type { RepoSocial } from "../../lib/repos";
import { useUser } from "../../lib/session";
import { Button } from "../ui/Button";
import { StarButton } from "./StarButton";
import { WatchMenu } from "./WatchMenu";

/**
 * The Watch · Star · Fork cluster of the Repository header. Fork is rendered disabled (it arrives with M11).
 * Without loaded `social` data (older server) the cluster is omitted entirely.
 */
export function RepoActions({ owner, repo, social }: { owner: string; repo: string; social?: RepoSocial }) {
  const user = useUser();
  if (!social) return null;
  return (
    <>
      <WatchMenu owner={owner} repo={repo} watchers={social.watchers} mode={social.watching} signedIn={!!user} />
      <StarButton owner={owner} repo={repo} stars={social.stars} starred={social.starred} signedIn={!!user} />
      <Button variant="outline" size="sm" disabled title="Forking arrives in a later release"><Icon name="fork" size={14} /> Fork<span className="rounded-full bg-muted px-1.5 text-[11px] text-muted-foreground">{social.forks}</span></Button>
    </>
  );
}
