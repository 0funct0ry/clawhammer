import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { DiffView } from "../components/DiffView";
import { Who } from "../components/Who";
import { useShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "../parts/RepoHead";
import { COMMITS, DIFF1, person } from "../mock/data";

/** One commit (not drawn in the mockup; built from its parts): message, author, trailers, Verified chip and the diff. */
export function RepoCommitMock({ owner, repo, sha }: { owner: string; repo: string; sha: string }) {
  const [agents] = useShowAgents();
  const c = COMMITS.find((x) => x[0] === sha) ?? COMMITS[0];
  const [s, m, a, t, v, ag] = c;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" />
      <h1 className="h1">{m} <span className="num">{s}</span></h1>
      <div className="row" style={{ margin: "8px 0 14px" }}>{ag && agents ? <Who k={a} /> : <b>{person(a)?.name}</b>}<span className="hint">committed {t}</span>{v ? <Chip tone="ok">Verified</Chip> : <Chip>Unverified</Chip>}</div>
      {ag && agents && <Box style={{ padding: "10px 12px", marginBottom: 14 }}><code className="hint">Generated-by: scout (anthropic/claude-opus-5-5)<br />Co-authored-by: Daniel Brooks</code></Box>}
      <DiffView path="internal/retry/backoff.go" rows={DIFF1} adds={6} dels={1} />
    </div>
  );
}
