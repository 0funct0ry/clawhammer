import { JobPage } from "./JobPage";
import { RunPage } from "./RunPage";
import { RepoHead } from "../parts/RepoHead";

/** A Run (`/:owner/:repo/runs/:n`) or one of its Jobs (`…/jobs/:jobId`; the id is the Job's ULID). */
export function RunDetail({ owner, repo, n, job }: { owner: string; repo: string; n: string; job?: string }) {
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="runs" />
      {job ? <JobPage owner={owner} repo={repo} n={n} jobId={job} /> : <RunPage owner={owner} repo={repo} n={n} />}
    </div>
  );
}
