import { useMemo, useState } from "react";
import { Badge } from "../components/ui/Badge";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { CardAction } from "../components/ui/CardAction";
import { CardContent } from "../components/ui/CardContent";
import { CardHeader } from "../components/ui/CardHeader";
import { CardTitle } from "../components/ui/CardTitle";
import { EmptyState } from "../components/ui/EmptyState";
import { Input } from "../components/ui/Input";
import { Segmented } from "../components/ui/Segmented";
import { Icon } from "../icons/Icon";
import type { Repo } from "../lib/repos";
import { useApiGet } from "../lib/useApiGet";
import { useNavigate } from "../router/hooks";
import { Link } from "../router/Link";

const FILTERS = [{ value: "all", label: "All" }, { value: "sources", label: "Sources" }, { value: "forks", label: "Forks" }, { value: "mirrors", label: "Mirrors" }];

/** Dashboard right column "Repositories": the Repositories for the current dashboard context (GET /repos[?owner=]), with a find box and All/Sources/Forks/Mirrors filter, and a New button. */
export function RepoList({ owner }: { owner?: string }) {
  const navigate = useNavigate();
  const [q, setQ] = useState("");
  const [f, setF] = useState("all");
  const s = useApiGet<{ repos: Repo[] }>(owner ? `/repos?owner=${encodeURIComponent(owner)}` : "/repos");
  const shown = useMemo(() => (s.data?.repos ?? []).filter((r) => {
    if (q && !`${r.owner}/${r.name}`.toLowerCase().includes(q.toLowerCase())) return false;
    if (f === "forks") return !!r.is_fork;
    if (f === "mirrors") return !!r.is_mirror;
    if (f === "sources") return !r.is_fork && !r.is_mirror;
    return true;
  }), [s.data, q, f]);
  return (
    <Card>
      <CardHeader><CardTitle>Repositories</CardTitle><CardAction><Button size="sm" onClick={() => navigate("/new/repo")}><Icon name="plus" size={13} />New</Button></CardAction></CardHeader>
      <CardContent className="grid gap-2.5 px-3 pb-2 pt-3">
        <Input aria-label="Find a repository" placeholder="Find a repository…" value={q} onChange={(e) => setQ(e.target.value)} />
        <Segmented label="Repository filter" options={FILTERS} value={f} onChange={setF} />
        {s.loading && <p role="status" className="m-0 text-muted-foreground">Loading…</p>}
        {s.data && shown.length === 0 && <EmptyState icon="repo" title={q || f !== "all" ? "No matching Repositories" : "No Repositories yet"} description={!q && f === "all" ? "Create one to get started." : undefined} />}
      </CardContent>
      <ul className="m-0 list-none p-0">
        {shown.map((r) => (
          <li key={r.id} className="border-t border-border-subtle first:border-t-0">
            <Link to={`/${r.owner}/${r.name}`} className="flex items-center gap-2.5 px-3.5 py-2 text-foreground no-underline hover:bg-accent">
              <span className="min-w-0 flex-1 truncate"><span className="text-muted-foreground">{r.owner}/</span><b>{r.name}</b></span>
              {r.visibility !== "public" && <Badge variant="outline">{r.visibility}</Badge>}
            </Link>
          </li>
        ))}
      </ul>
    </Card>
  );
}
