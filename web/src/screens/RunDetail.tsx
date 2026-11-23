import { EmptyState } from "../components/EmptyState";
import { RepoHead } from "../parts/RepoHead";

/** A Run or one of its Jobs. Runs arrive in M13; until then every Run number shows the Runs empty state. */
export function RunDetail({ owner, repo }: { owner: string; repo: string; job?: string }) {
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="runs" />
      <EmptyState title="No Runs yet" hint={<>Add <code>.clawhammer/pipeline.yaml</code> or <code>.toml</code> to start one.</>} />
    </div>
  );
}
