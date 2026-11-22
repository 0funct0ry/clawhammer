import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { Table } from "../components/Table";
import { RepoHead } from "../parts/RepoHead";
import { BRANCHES, TAGS } from "../mock/data";

/** Branches (ahead/behind main, protection) and tags, in the mockup's box and table style. */
export function RepoBranchesMock({ owner, repo }: { owner: string; repo: string }) {
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" />
      <Box title="Branches" right="14">
        <Table rows={BRANCHES} columns={[
          { key: "n", header: "Branch", render: (b) => <><code>{b.name}</code> {b.protected && <Chip tone="bronze">protected</Chip>}</> },
          { key: "a", header: "Ahead / behind main", render: (b) => `${b.ahead} / ${b.behind}` },
        ]} />
      </Box>
      <Box title="Tags" right="9" style={{ marginTop: 14 }}>
        <Table rows={TAGS} columns={[{ key: "n", header: "Tag", render: (t) => <code>{t.name}</code> }, { key: "a", header: "Created", render: (t) => <span className="hint">{t.ago}</span> }]} />
      </Box>
    </div>
  );
}
