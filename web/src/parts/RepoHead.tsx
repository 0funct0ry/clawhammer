import { Chip } from "../components/Chip";
import { Tabs } from "../components/Tabs";
import { useShowAgents } from "../lib/agentFeatures";
import { Link } from "../router/Link";
import { REPOS } from "../mock/data";

/** Mockup `repoHead()`: owner/repo crumbs with visibility chip (`visibility` from the real Repository, else the mock), then the Repository sub-nav (Leases only with agent features on). */
export function RepoHead({ owner, repo, tab, visibility }: { owner: string; repo: string; tab: string; visibility?: string }) {
  const [agents] = useShowAgents();
  const b = `/${owner}/${repo}`;
  const vis = visibility ?? REPOS.find((r) => r.n === repo)?.vis ?? "private";
  const items = [
    { id: "code", label: "Code", to: b }, { id: "issues", label: "Issues", to: `${b}/issues`, count: 14 },
    { id: "pulls", label: "Pull Requests", to: `${b}/pulls`, count: 6 }, { id: "runs", label: "Runs", to: `${b}/runs` },
    { id: "releases", label: "Releases", to: `${b}/releases`, count: 9 },
    ...(agents ? [{ id: "leases", label: "Leases", to: `${b}/leases`, count: 4 }] : []),
    { id: "settings", label: "Settings", to: `${b}/settings${agents ? "/agents" : ""}` },
  ];
  return (
    <>
      <div className="crumbs"><Link to={`/${owner}`}>{owner}</Link>/<b>{repo}</b><Chip>{vis}</Chip></div>
      <Tabs items={items} active={tab} />
    </>
  );
}
