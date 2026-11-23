import { CollabList } from "../parts/CollabList";
import { RepoGate } from "./RepoGate";

/** Issue list of a Repository (see CollabList): query box with SPEC §9.2 syntax, filter bar, bulk actions, numbered pages, New Issue (`c`) opening the /issues/new page. */
export function IssueList({ owner, repo }: { owner: string; repo: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <CollabList kind="issues" owner={owner} repo={repo} visibility={d.repo.visibility} />}</RepoGate>;
}
