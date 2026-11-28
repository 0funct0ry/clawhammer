import { useState } from "react";
import { BrowseError } from "../components/BrowseError";
import { DiffFiles } from "../components/DiffFiles";
import { ForkPullPanel } from "../components/repo/ForkPullPanel";
import { NewPullForm } from "../components/repo/NewPullForm";
import { RefSelect } from "../components/repo/RefSelect";
import { Badge } from "../components/ui/Badge";
import { Card } from "../components/ui/Card";
import { Icon } from "../icons/Icon";
import { api } from "../lib/api";
import { ago, repoApi, repoBase, short, type CompareDoc, type RefDoc } from "../lib/browse";
import { pullPath } from "../lib/pulls";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { Link } from "../router/Link";
import { useNavigate } from "../router/hooks";
import { RepoGate } from "./RepoGate";

/**
 * Compare / New Pull Request for `<base>...<head>` (three-dot: from the merge base). Base and compare pickers, an "Able to merge"
 * status, the commits/files/contributors strip, the new Pull Request form for signed-in users and the diff. This is the canonical
 * way to open a Pull Request. With no range it offers the pickers only (base defaults to the default branch).
 */
export function RepoCompare({ owner, repo, range = "" }: { owner: string; repo: string; range?: string }) {
  return <RepoGate owner={owner} repo={repo}>{(d) => <CompareBody owner={owner} repo={repo} range={range} def={d.repo.default_branch} visibility={d.repo.visibility} />}</RepoGate>;
}

function CompareBody({ owner, repo, range, def, visibility }: { owner: string; repo: string; range: string; def: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const user = useUser();
  const nav = useNavigate();
  const [ws, setWs] = useState(false);
  const [baseRef, headRef] = range.includes("...") ? range.split("...") : [def, ""];
  const go = (b: string, h: string) => nav(`${base}/compare/${b}...${h}`);
  const branches = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/branches`);
  const tags = useApiGet<{ items: RefDoc[] }>(`${repoApi(owner, repo)}/refs/tags`);
  const names = [...(branches.data?.items ?? []), ...(tags.data?.items ?? [])].map((r) => r.name);
  const url = headRef ? `${repoApi(owner, repo)}/compare/${range.split("/").map(encodeURIComponent).join("/")}` : null;
  const s = useApiGet<CompareDoc>(url ? `${url}${ws ? "?ignore_ws=1" : ""}` : null);
  const c = s.data;
  return (
    <>
      <RepoHead owner={owner} repo={repo} tab="pulls" visibility={visibility} />
      <div className="page">
        <h2 className="m-0 text-base font-semibold">{headRef ? "Comparing changes" : "Compare changes"}</h2>
        <p className="mb-3 mt-1 text-muted-foreground">Choose two branches to see what changed or to start a new Pull Request.</p>
        <div className="mb-4 flex flex-wrap items-center gap-2">
          <RefSelect label="base" value={baseRef} names={names} onChange={(v) => go(v, headRef)} />
          <span role="img" aria-label="from" className="text-muted-foreground">←</span>
          <RefSelect label="compare" value={headRef} names={names} onChange={(v) => go(baseRef, v)} />
          {c && c.mergeable === "clean" && <Badge variant="success"><Icon name="check" size={12} /> Able to merge</Badge>}
          {c && c.mergeable === "conflicts" && <Badge variant="warning">Can’t automatically merge</Badge>}
          {c && c.ahead === 0 && <Badge variant="secondary">Nothing to compare</Badge>}
          {c && <><Badge variant="success">{c.ahead} ahead</Badge><Badge>{c.behind} behind</Badge></>}
        </div>
        {user && <ForkPullPanel owner={owner} repo={repo} base={baseRef} onCreated={(i) => nav(pullPath(owner, repo, i.number))} />}
        {!headRef && <Card className="p-6 text-muted-foreground">Pick a compare branch above.</Card>}
        {s.loading && !c && headRef && <p className="sub" role="status">Loading…</p>}
        {s.error && <BrowseError error={s.error} home={base} />}
        {c && (
          <>
            {user && c.ahead > 0 && <div className="mb-5"><NewPullForm key={range} owner={owner} repo={repo} head={headRef} base={baseRef} onCreated={(i) => nav(pullPath(owner, repo, i.number))} /></div>}
            {!user && c.ahead > 0 && <p className="text-muted-foreground"><Link to="/login">Sign in</Link> to open a Pull Request from these changes.</p>}
            <div role="group" aria-label="Summary" className="mb-4 flex flex-wrap gap-6 border-y border-border py-3 text-[13px]">
              <span className="flex items-center gap-1.5"><Icon name="commit" size={14} /><b>{c.commits.length}</b> commit{c.commits.length === 1 ? "" : "s"}</span>
              <span className="flex items-center gap-1.5"><Icon name="file" size={14} /><b>{c.files.length}</b> file{c.files.length === 1 ? "" : "s"} changed</span>
              <span className="flex items-center gap-1.5"><Icon name="users" size={14} /><b>{c.contributors?.length ?? 0}</b> contributor{(c.contributors?.length ?? 0) === 1 ? "" : "s"}</span>
            </div>
            <Card className="mb-4">
              {c.commits.length === 0 ? <p className="m-0 p-4 text-muted-foreground">Nothing to compare: the branches are identical.</p> : (
                <ul className="m-0 list-none p-0">
                  {c.commits.map((x) => (
                    <li key={x.sha} className="flex items-center gap-3 border-b border-border-subtle px-4 py-2 last:border-0">
                      <span className="flex-1"><Link to={`${base}/commit/${x.sha}`}>{x.subject}</Link><span className="block text-xs text-muted-foreground">{x.author.name}, {ago(x.author.when)}</span></span>
                      <code>{short(x.sha)}</code>
                    </li>
                  ))}
                </ul>
              )}
            </Card>
            <DiffFiles files={c.files} ignoreWs={ws} onIgnoreWs={setWs}
              loadFile={async (p) => (await api<CompareDoc>("GET", `${url}?path=${encodeURIComponent(p)}${ws ? "&ignore_ws=1" : ""}`)).files.find((f) => f.path === p)} />
          </>
        )}
      </div>
    </>
  );
}
