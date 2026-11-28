import { PageContainer } from "../components/layout/PageContainer";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";
import type { Repo } from "../lib/repos";
import { useApiGet } from "../lib/useApiGet";
import { ExploreRepoRow } from "../parts/ExploreRepoRow";

/** Starred Repositories (`/-/starred`, GET /user/starred): the Repositories you starred and can still read, as Explore-style rows. */
export function Starred() {
  const s = useApiGet<{ repos: Repo[] }>("/user/starred");
  const rows = s.data?.repos ?? [];
  return (
    <PageContainer size="default">
      <h1 className="mb-4 mt-0 text-xl font-bold tracking-tight">Starred</h1>
      <Card>
        {s.loading && <p role="status" className="m-0 p-3 text-muted-foreground">Loading…</p>}
        {s.error && <p role="alert" className="m-0 p-3 text-destructive">{s.error.message}</p>}
        {s.data && rows.length === 0 && <EmptyState icon="star" title="No starred Repositories" description="Star a Repository to find it here later." />}
        <ul className="m-0 list-none p-0">{rows.map((r) => <ExploreRepoRow key={r.id} repo={r} />)}</ul>
      </Card>
    </PageContainer>
  );
}
