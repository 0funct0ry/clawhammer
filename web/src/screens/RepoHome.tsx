import { Chip } from "../components/Chip";
import type { RepoResponse } from "../lib/repos";
import { Link } from "../router/Link";
import { EmptyRepo } from "./EmptyRepo";
import { RepoTree } from "./RepoTree";

/**
 * A real Repository's home: an empty Repository shows the quick-setup (HTTP and SSH clone URLs);
 * otherwise the code browser's directory view (`rest` is the `<ref>/<path>` tail, empty for the
 * default branch).
 */
export function RepoHome({ data, rest = "" }: { data: RepoResponse; rest?: string }) {
  const { repo, clone } = data;
  if (!repo.empty) return <RepoTree data={data} rest={rest} />;
  return (
    <div className="page">
      <div className="crumbs"><Link to={`/${repo.owner}`}>{repo.owner}</Link>/<b>{repo.name}</b><Chip>{repo.visibility}</Chip></div>
      {repo.description && <p className="sub">{repo.description}</p>}
      <EmptyRepo clone={clone} branch={repo.default_branch} />
    </div>
  );
}
