import { CollabList } from "../parts/CollabList";
import { RepoGate } from "./RepoGate";

/** Pull Request list of a Repository (see CollabList): head → base, review badge, filter bar with Reviewer, bulk actions, numbered pages, New Pull Request (`c`). */
export function PullList({ owner, repo }: { owner: string; repo: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <CollabList kind="pulls" owner={owner} repo={repo} visibility={d.repo.visibility} />}</RepoGate>;
}
