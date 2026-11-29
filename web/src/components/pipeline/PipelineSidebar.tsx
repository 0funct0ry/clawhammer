import { pipelinesApi, pipelineUrl, type PipelineSummary } from "../../lib/pipelines";
import { useApiGet } from "../../lib/useApiGet";
import { useRepo } from "../../lib/useRepo";
import { Link } from "../../router/Link";
import { Badge } from "../ui/Badge";

/**
 * Runs sidebar: "All Runs", one entry per Pipeline with a yaml/toml badge and a red dot when its file is invalid, then the
 * Management links (Edit Pipeline, Secrets, Runners). `active` is `"all"` or a Pipeline stem. Lists the default branch's Pipelines;
 * renders just the fixed links while loading or when the Pipelines feature is off.
 */
export function PipelineSidebar({ owner, repo, active }: { owner: string; repo: string; active: string }) {
  const s = useApiGet<{ pipelines: PipelineSummary[] }>(pipelinesApi(owner, repo));
  const b = `/${owner}/${repo}`;
  const item = (to: string, on: boolean, children: React.ReactNode) => (
    <li key={to}><Link to={to} aria-current={on ? "page" : undefined} className={`flex items-center gap-2 rounded-md px-2 py-1.5 text-[13px] no-underline ${on ? "bg-primary-soft font-semibold text-primary" : "text-foreground hover:bg-accent"}`}>{children}</Link></li>
  );
  const branch = useRepo(owner, repo).data?.repo.default_branch ?? "main";
  const first = s.data?.pipelines[0];
  const editTo = first ? `${b}/edit/${encodeURIComponent(branch)}/${first.path}` : `${b}/new/${encodeURIComponent(branch)}/.clawhammer`;
  return (
    <nav aria-label="Pipelines" className="w-52 flex-none text-[13px]">
      <ul className="m-0 list-none p-0">
        {item(`${b}/runs`, active === "all", "All Runs")}
      </ul>
      <h4 className="mx-2 mb-1 mt-3 text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">Pipelines</h4>
      <ul className="m-0 list-none p-0">
        {s.data?.pipelines.map((p) => item(pipelineUrl(owner, repo, p.stem), active === p.stem, (
          <>
            <span className="min-w-0 flex-1 truncate">{p.name}</span>
            {!p.valid && <span role="img" aria-label="invalid" title={p.last_error} className="size-2 flex-none rounded-full bg-destructive" />}
            <Badge variant="secondary">{p.format}</Badge>
          </>
        )))}
        {s.data && s.data.pipelines.length === 0 && <li className="px-2 py-1 text-muted-foreground">None yet</li>}
      </ul>
      <h4 className="mx-2 mb-1 mt-3 text-[11px] font-semibold uppercase tracking-wide text-muted-foreground">Management</h4>
      <ul className="m-0 list-none p-0">
        {item(editTo, false, "Edit Pipeline")}
        {item(`${b}/settings/secrets`, false, "Secrets")}
        {item(`${b}/settings/runners`, false, "Runners")}
      </ul>
    </nav>
  );
}
