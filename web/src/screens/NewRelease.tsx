import { BrowseError } from "../components/BrowseError";
import { ReleaseEditor } from "../components/releases/ReleaseEditor";
import { Card } from "../components/ui/Card";
import type { RefDoc } from "../lib/browse";
import { repoApi, repoBase } from "../lib/browse";
import { releasesApi, tagApi, type ReleaseJson } from "../lib/releases";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { RepoGate } from "./RepoGate";

/** `/{owner}/{repo}/releases/new` and `/releases/edit/*` (`tag` set): loads the branches, tags and, when editing, the Release, then renders the form. */
export function NewRelease({ owner, repo, tag }: { owner: string; repo: string; tag?: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <Body owner={owner} repo={repo} tag={tag} def={d.repo.default_branch} visibility={d.repo.visibility} />}</RepoGate>;
}

function Body({ owner, repo, tag, def, visibility }: { owner: string; repo: string; tag?: string; def: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const br = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/branches`);
  const tg = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/tags`);
  const rel = useApiGet<ReleaseJson>(tag ? `${releasesApi(owner, repo)}/${tagApi(tag)}` : null);
  const err = br.error ?? tg.error ?? rel.error;
  const ready = br.data && tg.data && (!tag || rel.data);
  return (
    <>
      <RepoHead owner={owner} repo={repo} tab="releases" visibility={visibility} />
      <div className="page">
        <h2 className="mb-3 text-base font-semibold">{tag ? `Edit ${tag}` : "New release"}</h2>
        {err && <BrowseError error={err} home={`${base}/releases`} />}
        {!ready && !err && <p className="sub" role="status">Loading…</p>}
        {ready && <Card className="p-5"><ReleaseEditor key={rel.data?.id ?? "new"} owner={owner} repo={repo} release={rel.data} initialTag={new URLSearchParams(window.location.search).get("tag") ?? ""} branches={br.data!.items.map((b) => b.name)} tags={tg.data!.items.map((t) => t.name)} defaultBranch={def} /></Card>}
      </div>
    </>
  );
}
