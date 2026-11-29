import { EmptyState } from "../components/EmptyState";
import { PipelineSidebar } from "../components/pipeline/PipelineSidebar";
import { RepoHead } from "../parts/RepoHead";

/** Runs list. Runs arrive with the Runner (M13); until then this renders the SPEC §19.5 empty state, inside the Repository header and the Pipelines sidebar when `owner`/`repo` are given. */
export function RunList({ owner, repo }: { owner?: string; repo?: string }) {
  const empty = <EmptyState title="No Runs yet" hint={<>Add <code>.clawhammer/pipeline.yaml</code> or <code>.toml</code> to start one.</>} />;
  return (
    <div className="page">
      {owner && repo ? <RepoHead owner={owner} repo={repo} tab="runs" /> : <h1 className="h1">Runs</h1>}
      {owner && repo ? (
        <div className="flex flex-wrap items-start gap-6"><PipelineSidebar owner={owner} repo={repo} active="all" /><div className="min-w-0 flex-1">{empty}</div></div>
      ) : empty}
    </div>
  );
}
