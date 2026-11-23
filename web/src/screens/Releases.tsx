import { EmptyState } from "../components/EmptyState";
import { RepoHead } from "../parts/RepoHead";

/** Releases. Releases arrive in M17; until then an empty state under the Repository header. */
export function Releases({ owner, repo }: { owner: string; repo: string }) {
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="releases" />
      <EmptyState title="No Releases yet" hint="A Release is published from a tag, with notes and downloadable assets." />
    </div>
  );
}
