/**
 * Bar chart of commits per bucket (day, or week for long periods). Heights are relative to the busiest bucket; each
 * bar carries a text alternative ("Nov 20: 3 commits") so the chart is readable without sight. `labels` shows one
 * short caption per bar when there are few enough to fit.
 */
export function CommitBars({ items }: { items: { date: string; commits: number }[] }) {
  const max = Math.max(1, ...items.map((i) => i.commits));
  const labelled = items.length <= 14;
  return (
    <div role="img" aria-label={`Commits per ${items.length > 0 ? "day" : "period"}: ${items.reduce((n, i) => n + i.commits, 0)} in total`} className="flex h-[90px] items-end gap-1.5">
      {items.map((i) => (
        <div key={i.date} title={`${i.date}: ${i.commits} commit${i.commits === 1 ? "" : "s"}`} className="flex h-full flex-1 flex-col items-center justify-end gap-1">
          <div style={{ height: `${Math.max(i.commits ? 4 : 1, (i.commits / max) * 100)}%` }} className="w-full rounded-t bg-primary" data-testid="bar" />
          {labelled && <span className="text-[10px] text-muted-foreground">{i.date.slice(8)}</span>}
        </div>
      ))}
    </div>
  );
}
