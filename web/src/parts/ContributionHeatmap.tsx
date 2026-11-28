export type ContributionDay = { date: string; Commits: number; Issues: number; Pulls: number; Reviews: number };

const total = (d?: ContributionDay) => (d ? d.Commits + d.Issues + d.Pulls + d.Reviews : 0);
const level = (n: number) => (n === 0 ? 0 : n < 2 ? 1 : n < 4 ? 2 : n < 7 ? 3 : 4);
const SHADE = ["bg-muted", "bg-primary/25", "bg-primary/45", "bg-primary/70", "bg-primary"];

/**
 * Year-long contribution heatmap: one cell per day (weeks as columns, Sunday on top) ending at `today`, shaded by
 * the day's total of commits, Issues, Pull Requests and reviews. Props: `days` (counts from GET /users/{u}/contributions;
 * missing days count as zero) and `today` (YYYY-MM-DD, UTC; defaults to now). Each cell has a title and aria-label with the count.
 * The grid is a labelled group, not a data table, so it reads as one summary line for screen readers.
 */
export function ContributionHeatmap({ days, today }: { days: ContributionDay[]; today?: string }) {
  const by = new Map(days.map((d) => [d.date, d]));
  const end = new Date(`${today ?? new Date().toISOString().slice(0, 10)}T00:00:00Z`);
  const start = new Date(end);
  start.setUTCDate(start.getUTCDate() - 52 * 7 - end.getUTCDay());
  const weeks: { date: string; n: number }[][] = [];
  for (const d = new Date(start); d <= end; d.setUTCDate(d.getUTCDate() + 1)) {
    if (d.getUTCDay() === 0) weeks.push([]);
    const key = d.toISOString().slice(0, 10);
    weeks[weeks.length - 1]!.push({ date: key, n: total(by.get(key)) });
  }
  const sum = days.reduce((a, d) => a + total(d), 0);
  return (
    <figure className="m-0">
      <div role="group" aria-label={`${sum} contributions in the last year`} className="flex gap-[3px] overflow-x-auto pb-1">
        {weeks.map((w, i) => (
          <div key={i} className="flex flex-col gap-[3px]">
            {w.map((c) => <span key={c.date} role="img" title={`${c.n} on ${c.date}`} aria-label={`${c.n} contributions on ${c.date}`} className={`size-[11px] rounded-[2px] ${SHADE[level(c.n)]}`} />)}
          </div>
        ))}
      </div>
      <figcaption className="mt-1 text-xs text-muted-foreground">{sum} contributions in the last year</figcaption>
    </figure>
  );
}
