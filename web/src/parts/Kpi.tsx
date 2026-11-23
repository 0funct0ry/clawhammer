/** One dashboard KPI tile: a big number (or "–" while loading) over a caption. */
export function Kpi({ label, value }: { label: string; value: number | string | undefined }) {
  return (
    <div className="min-w-32 rounded-lg border border-border bg-card px-4 py-2.5">
      <div className="text-2xl font-bold tracking-tight">{value ?? "–"}</div>
      <div className="text-xs text-muted-foreground">{label}</div>
    </div>
  );
}
