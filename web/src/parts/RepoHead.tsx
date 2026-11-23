import { Chip } from "../components/Chip";
import { Tabs } from "../components/Tabs";
import { useShowAgents } from "../lib/agentFeatures";
import { useRepo } from "../lib/useRepo";
import { Link } from "../router/Link";

/**
 * Mockup `repoHead()`: owner/repo crumbs with the real visibility chip, then the Repository
 * sub-nav. Tab counts (open Issues, open Pull Requests, Releases) come from GET /repos/{o}/{r}
 * `counts`; zero counts are omitted. `visibility` overrides the loaded value right after a change.
 * Leases appear only with agent features on.
 */
export function RepoHead({ owner, repo, tab, visibility }: { owner: string; repo: string; tab: string; visibility?: string }) {
  const [agents] = useShowAgents();
  const info = useRepo(owner, repo);
  const c = info.data?.counts;
  const n = (v?: number) => (v ? v : undefined);
  const b = `/${owner}/${repo}`;
  const vis = visibility ?? info.data?.repo.visibility;
  const items = [
    { id: "code", label: "Code", to: b }, { id: "issues", label: "Issues", to: `${b}/issues`, count: n(c?.open_issues) },
    { id: "pulls", label: "Pull Requests", to: `${b}/pulls`, count: n(c?.open_pulls) }, { id: "runs", label: "Runs", to: `${b}/runs` },
    { id: "releases", label: "Releases", to: `${b}/releases`, count: n(c?.releases) },
    ...(agents ? [{ id: "leases", label: "Leases", to: `${b}/leases` }] : []),
    { id: "settings", label: "Settings", to: `${b}/settings` },
  ];
  return (
    <>
      <div className="crumbs"><Link to={`/${owner}`}>{owner}</Link>/<b>{repo}</b>{vis && <Chip>{vis}</Chip>}</div>
      <Tabs items={items} active={tab} />
    </>
  );
}
