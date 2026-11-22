import { Avatar } from "../components/Avatar";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { Kbd } from "../components/Kbd";
import { Markdown } from "../components/Markdown";
import { Menu } from "../components/Menu";
import { StatusIcon } from "../components/StatusIcon";
import { toast } from "../components/toastBus";
import { Icon } from "../icons/Icon";
import { useShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { useNavigate } from "../router/hooks";
import { REPOS, TREE } from "../mock/data";

/** Mock Repository code page for the still-fake Organization Repositories (mockup `V.repo`): ref and file buttons, last commit header, tree, README, and the About / Agent context* / Latest Release / Pipelines sidebar. */
export function RepoCodeMock({ owner, repo }: { owner: string; repo: string }) {
  const [agents] = useShowAgents();
  const navigate = useNavigate();
  const b = `/${owner}/${repo}`;
  const meta = REPOS.find((r) => r.n === repo);
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" />
      <div className="row" style={{ marginBottom: 12 }}>
        <Button onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "w" }))}><Icon name="branch" size={14} />main<Kbd>w</Kbd></Button>
        <Link to={`${b}/branches`} className="hint">14 branches, 9 tags</Link>
        <span style={{ flex: 1 }} />
        <Button onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "t" }))}>Go to file<Kbd>t</Kbd></Button>
        <Menu label="Clone" trigger="Clone" items={[
          { id: "ssh", group: "SSH", icon: <Icon name="link" />, label: <code>ssh://git@forge.northwind.dev:2222/{owner}/{repo}.git</code>, onSelect: () => toast(`Copied ssh://git@forge.northwind.dev:2222/${owner}/${repo}.git`) },
          { id: "http", group: "HTTP", icon: <Icon name="link" />, label: <code>https://forge.northwind.dev/{owner}/{repo}.git</code>, onSelect: () => toast(`Copied https://forge.northwind.dev/${owner}/${repo}.git`) },
        ]} />
        <Button variant="pri" onClick={() => navigate(`${b}/pulls/57`)}>Open Pull Request</Button>
      </div>
      <div className="grid2">
        <div>
          <Box plain title={<><Avatar who="daniel" sm /><b>Daniel Brooks</b><Link to={`${b}/commit/a91f0c2`} className="hint">Merge #54: tidy worker shutdown</Link><Chip tone="ok" style={{ marginLeft: 6 }}>Verified</Chip></>} right={<><Link to={`${b}/commit/a91f0c2`}><code>a91f0c2</code></Link>, 4 h ago, <Link to={`${b}/commits`}>1,204 commits</Link></>}>
            <div className="tree">
              {TREE.map(([k, n, m, a]) => (
                <Link key={n} to={k === "d" ? (n === "internal" ? `${b}/blob/internal/retry/backoff.go` : `${b}/tree/${n}`) : `${b}/blob/${n}`}>
                  {k === "d" ? <svg width="15" height="15" viewBox="0 0 24 24" aria-hidden="true"><path d="M3 6h7l2 2h9v11H3z" fill="var(--blue)" opacity=".85" /></svg> : <svg width="15" height="15" viewBox="0 0 24 24" aria-hidden="true"><path d="M6 3h8l4 4v14H6z" fill="none" stroke="var(--muted)" strokeWidth="1.6" /></svg>}
                  <span>{n}</span><span className="msg">{m}</span><span className="age">{a}</span>
                </Link>
              ))}
            </div>
          </Box>
          <Box title="README.md" style={{ marginTop: 14 }}>
            <Markdown>
              <h2>{repo}</h2><p>Core HTTP API and background workers for Atlas. Go 1.23, Postgres 16.</p>
              <h3>Develop</h3><pre><code>{"make dev      # API on :8080 with live reload\nmake test     # unit + integration"}</code></pre>
              <p>Pipelines live in <code>.clawhammer/</code>. Agents read <code>AGENTS.md</code> first.</p>
            </Markdown>
          </Box>
        </div>
        <aside className="side">
          <section><h5>About</h5><p style={{ margin: "0 0 8px" }}>{meta?.d ?? "Core HTTP API and background workers"}</p><div className="row hint" style={{ flexWrap: "wrap", gap: 6 }}><Chip>{meta?.lang ?? "Go"}</Chip><Chip>MIT</Chip><Chip>1.4 MB</Chip></div></section>
          {agents && <section><h5>Agent context</h5><div className="box" style={{ padding: "10px 12px", fontSize: 12, borderColor: "var(--violet)" }}>
            <div className="row" style={{ marginBottom: 4 }}><b>AGENTS.md</b><Chip tone="violet">read by agents</Chip></div>
            <div className="mono" style={{ color: "var(--muted)", lineHeight: 1.55 }}>## Build and test<br />make test (needs Docker)<br />Never edit migrations/ in place.<br />Keep handlers thin; logic in internal/service.</div>
            <Link to={`${b}/blob/AGENTS.md`} style={{ fontSize: 12 }}>Open AGENTS.md</Link></div></section>}
          <section><h5>Latest Release</h5><Link to={`${b}/releases`}>v0.9.0</Link> <span className="hint">3 days ago</span></section>
          <section><h5>Pipelines</h5><div className="row"><StatusIcon s="ok" /> ci <span className="hint">pipeline.yaml</span></div><div className="row" style={{ marginTop: 4 }}><StatusIcon s="ok" /> release <span className="hint">pipelines/release.toml</span></div></section>
        </aside>
      </div>
    </div>
  );
}
