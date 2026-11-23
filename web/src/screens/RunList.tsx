import { EmptyState } from "../components/EmptyState";
import { RepoHead } from "../parts/RepoHead";

/** Runs list. Runs arrive with the Runner (M13); until then this renders the SPEC §19.5 empty state, inside the Repository header when `owner`/`repo` are given. */
export function RunList({ owner, repo }: { owner?: string; repo?: string }) {
  return (
    <div className="page">
      {owner && repo ? <RepoHead owner={owner} repo={repo} tab="runs" /> : <h1 className="h1">Runs</h1>}
      <EmptyState title="No Runs yet" hint={<>Add <code>.clawhammer/pipeline.yaml</code> or <code>.toml</code> to start one.</>} />
    </div>
  );
}
