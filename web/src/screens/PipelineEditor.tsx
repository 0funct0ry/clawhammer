import { EmptyState } from "../components/EmptyState";
import { RepoHead } from "../parts/RepoHead";

/** `/{owner}/{repo}/pipeline/edit`: the Pipeline editor. Pipelines arrive in M13; until then the Repository header over an empty state. */
export function PipelineEditor({ owner, repo }: { owner: string; repo: string }) {
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="runs" />
      <EmptyState title="The Pipeline editor is not available yet" hint="Editing the Pipeline file with validation and a live preview arrives with Pipelines." />
    </div>
  );
}
