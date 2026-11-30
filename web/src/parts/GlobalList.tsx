import { useEffect, useMemo, useState } from "react";
import { PageContainer } from "../components/layout/PageContainer";
import { IssueRow } from "../components/IssueRow";
import { PullRow } from "../components/PullRow";
import { Button } from "../components/ui/Button";
import { ButtonGroup } from "../components/ui/ButtonGroup";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";
import { Input } from "../components/ui/Input";
import { Select } from "../components/ui/Select";
import type { IssuePage } from "../lib/issues";
import type { Repo } from "../lib/repos";
import { useLiveRev } from "../lib/useLiveRev";
import { useApiGet } from "../lib/useApiGet";
import { FilterNav, type FilterItem } from "./FilterNav";

const SORTS = [{ value: "updated", label: "Recently updated" }, { value: "created", label: "Newest" }, { value: "created-asc", label: "Oldest" }, { value: "comments", label: "Most commented" }];

/** Shared body of /issues and /pulls: left FilterNav (+ repository filter), Open/Closed toggle with counts, query box, Sort select and the result list. Builds the search query from the chosen filter token, state, repo, text and sort. */
export function GlobalList({ kind, filters, initial }: { kind: "issues" | "pulls"; filters: FilterItem[]; initial: string }) {
  const [filter, setFilter] = useState(initial);
  const [state, setState] = useState<"open" | "closed">("open");
  const [repo, setRepo] = useState("");
  const [text, setText] = useState("");
  const [sort, setSort] = useState("updated");
  const [dText, setDText] = useState("");
  useEffect(() => { const t = setTimeout(() => setDText(text), 250); return () => clearTimeout(t); }, [text]);
  const token = filters.find((f) => f.id === filter)?.token ?? "";
  const q = useMemo(() => [`is:${state}`, token, repo && `repo:${repo}`, `sort:${sort}`, dText].filter(Boolean).join(" "), [state, token, repo, sort, dText]);
  const liveRev = useLiveRev({ types: kind === "pulls" ? ["pull.*", "issue.*"] : ["issue.*"] });
  const s = useApiGet<IssuePage>(`/search/${kind}?q=${encodeURIComponent(q)}&n=${liveRev}`);
  const repos = useApiGet<{ repos: Repo[] }>("/repos");
  const names = (repos.data?.repos ?? []).map((r) => `${r.owner}/${r.name}`);
  const Row = kind === "pulls" ? PullRow : IssueRow;
  return (
    <PageContainer>
      <h1 className="mb-4 mt-0 text-xl font-bold tracking-tight">{kind === "pulls" ? "Pull Requests" : "Issues"}</h1>
      <div className="grid items-start gap-6 md:grid-cols-[220px_1fr]">
        <FilterNav items={filters} value={filter} onChange={setFilter} repos={names} repo={repo} onRepo={setRepo} />
        <div className="grid gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <ButtonGroup>
              <Button variant={state === "open" ? "secondary" : "outline"} size="sm" aria-pressed={state === "open"} onClick={() => setState("open")}>{s.data?.open_count ?? 0} Open</Button>
              <Button variant={state === "closed" ? "secondary" : "outline"} size="sm" aria-pressed={state === "closed"} onClick={() => setState("closed")}>{s.data?.closed_count ?? 0} Closed</Button>
            </ButtonGroup>
            <Input className="min-w-40 flex-1" aria-label={`Search ${kind === "pulls" ? "Pull Requests" : "Issues"}`} placeholder="Search…" value={text} onChange={(e) => setText(e.target.value)} />
            <Select label="Sort" options={SORTS} value={sort} onChange={setSort} className="w-44" />
          </div>
          <Card className="overflow-hidden">
            {s.loading && <p role="status" className="m-0 p-3 text-muted-foreground">Loading…</p>}
            {s.error && <p role="alert" className="m-0 p-3 text-destructive">{s.error.message}</p>}
            <div className="list">
              {s.data?.issues.map((i) => <Row key={i.id} issue={i} showRepo />)}
            </div>
            {s.data && s.data.issues.length === 0 && <EmptyState icon={kind === "pulls" ? "pr" : "issue"} title={`No ${kind === "pulls" ? "Pull Requests" : "Issues"} match`} description="Change the filter or the search text." />}
          </Card>
        </div>
      </div>
    </PageContainer>
  );
}
