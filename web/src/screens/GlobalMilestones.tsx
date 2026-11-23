import { useEffect, useState } from "react";
import { PageContainer } from "../components/layout/PageContainer";
import { Button } from "../components/ui/Button";
import { ButtonGroup } from "../components/ui/ButtonGroup";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";
import { Input } from "../components/ui/Input";
import { Progress } from "../components/ui/Progress";
import { Select } from "../components/ui/Select";
import { useApiGet } from "../lib/useApiGet";
import type { MilestonePage } from "../lib/shell";
import { Link } from "../router/Link";

const SORTS = [{ value: "closest", label: "Closest due date" }, { value: "furthest", label: "Furthest due date" }, { value: "most", label: "Most complete" }, { value: "least", label: "Least complete" }];

/** Milestones across every Repository you can read (/milestones, GET /search/milestones): Open/Closed with counts, search, Sort, and per-row progress. Read-only; editing happens in the Repository. */
export function GlobalMilestones() {
  const [state, setState] = useState<"open" | "closed">("open");
  const [text, setText] = useState("");
  const [q, setQ] = useState("");
  const [sort, setSort] = useState("closest");
  useEffect(() => { const t = setTimeout(() => setQ(text), 250); return () => clearTimeout(t); }, [text]);
  const s = useApiGet<MilestonePage>(`/search/milestones?state=${state}&sort=${sort}&q=${encodeURIComponent(q)}`);
  return (
    <PageContainer size="default">
      <h1 className="mb-4 mt-0 text-xl font-bold tracking-tight">Milestones</h1>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <ButtonGroup>
          <Button size="sm" variant={state === "open" ? "secondary" : "outline"} aria-pressed={state === "open"} onClick={() => setState("open")}>{s.data?.open_count ?? 0} Open</Button>
          <Button size="sm" variant={state === "closed" ? "secondary" : "outline"} aria-pressed={state === "closed"} onClick={() => setState("closed")}>{s.data?.closed_count ?? 0} Closed</Button>
        </ButtonGroup>
        <Input className="min-w-40 flex-1" aria-label="Search Milestones" placeholder="Search…" value={text} onChange={(e) => setText(e.target.value)} />
        <Select label="Sort" options={SORTS} value={sort} onChange={setSort} className="w-48" />
      </div>
      <Card>
        {s.loading && <p role="status" className="m-0 p-3 text-muted-foreground">Loading…</p>}
        {s.data && s.data.milestones.length === 0 && <EmptyState icon="milestone" title={`No ${state} Milestones`} description="Milestones created in a Repository show up here." />}
        <ul className="m-0 list-none p-0">
          {s.data?.milestones.map((m) => {
            const total = m.open_issues + m.closed_issues;
            const pct = total ? Math.round((m.closed_issues / total) * 100) : 0;
            return (
              <li key={m.id} className="grid gap-1 border-b border-border-subtle px-4 py-3 last:border-0">
                <div><Link to={`/${m.owner}/${m.repo}/issues?milestone=${encodeURIComponent(m.title)}`}><b>{m.title}</b></Link> <span className="text-muted-foreground">{m.owner}/{m.repo}</span></div>
                {m.due_on && <div className="text-xs text-muted-foreground">Due {new Date(m.due_on).toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" })}</div>}
                {m.description && <div className="text-muted-foreground">{m.description}</div>}
                <Progress value={pct} label={`${m.title} progress`} />
                <div className="text-xs text-muted-foreground">{pct}% complete · {m.open_issues} open · {m.closed_issues} closed</div>
              </li>
            );
          })}
        </ul>
      </Card>
    </PageContainer>
  );
}
