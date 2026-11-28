import { EmptyState } from "../components/EmptyState";
import { RepoHead } from "../parts/RepoHead";

/** `/{owner}/{repo}/releases/new`: the new-Release form. Releases arrive in M17; until then the Repository header over an empty state. */
export function NewRelease({ owner, repo }: { owner: string; repo: string }) {
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="releases" />
      <EmptyState title="Releases are not available yet" hint="Publishing a Release from a tag, with notes and assets, arrives with Releases." />
    </div>
  );
}
