import { useState } from "react";
import { repoApi, type RefDoc } from "../../lib/browse";
import { useApiGet } from "../../lib/useApiGet";
import { Card } from "../ui/Card";
import type { Issue } from "../../lib/issues";
import { NewPullForm } from "./NewPullForm";
import { RefSelect } from "./RefSelect";
import { Select } from "../ui/Select";

/**
 * "Open a Pull Request from a fork" panel of the Compare page. Lists the forks of the base Repository you can see (GET …/forks), lets you
 * choose one and a branch in it, then shows the New Pull Request form with `head_repo` set. Renders nothing when there are no forks. The
 * diff is not previewed for cross-repository heads: the Pull Request page shows it once opened.
 */
export function ForkPullPanel({ owner, repo, base, onCreated }: { owner: string; repo: string; base: string; onCreated: (i: Issue) => void }) {
  const forks = useApiGet<{ forks: { owner: string; name: string }[] }>(`${repoApi(owner, repo)}/forks`);
  const [fork, setFork] = useState("");
  const [branch, setBranch] = useState("");
  const [fo, fn] = fork.split("/");
  const branches = useApiGet<{ items: RefDoc[] }>(fork ? `${repoApi(fo, fn)}/refs/branches` : null);
  const list = forks.data?.forks ?? [];
  if (list.length === 0) return null;
  return (
    <Card className="mb-5 p-4">
      <h3 className="m-0 mb-2 text-sm font-semibold">Open a Pull Request from a fork</h3>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <Select label="head repository" value={fork} onChange={(v) => { setFork(v); setBranch(""); }} placeholder="head repository…" className="min-w-52" options={list.map((f) => ({ value: `${f.owner}/${f.name}`, label: `${f.owner}/${f.name}` }))} />
        {fork && <RefSelect label="compare" value={branch} names={(branches.data?.items ?? []).map((r) => r.name)} onChange={setBranch} />}
      </div>
      {fork && branch && <NewPullForm key={`${fork}:${branch}:${base}`} owner={owner} repo={repo} head={branch} base={base} headRepo={fork} onCreated={onCreated} />}
    </Card>
  );
}
