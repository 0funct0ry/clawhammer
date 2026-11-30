export type ContributionDay = { date: string; Commits: number; Issues: number; Pulls: number; Reviews: number };

const total = (d?: ContributionDay) => (d ? d.Commits + d.Issues + d.Pulls + d.Reviews : 0);
const level = (n: number) => (n === 0 ? 0 : n < 3 ? 1 : n < 6 ? 2 : 3);
const SHADE = ["bg-muted", "bg-[color-mix(in_srgb,var(--primary)_25%,var(--muted))]", "bg-[color-mix(in_srgb,var(--primary)_55%,var(--muted))]", "bg-primary"];

/** Total contributions across `days`, for the card title ("N contributions in the last year"). */
export const contributionTotal = (days: ContributionDay[]) => days.reduce((a, d) => a + total(d), 0);

/**
 * Year-long contribution heatmap filling its container: one cell per day (weeks as columns, Sunday on top) ending at `today`, shaded by
 * the day's total of commits, Issues, Pull Requests and reviews. Props: `days` (counts from GET /users/{u}/contributions;
 * missing days count as zero) and `today` (YYYY-MM-DD, UTC; defaults to now). A Less/More legend sits underneath. Each cell has a title and aria-label with the count.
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
  const sum = contributionTotal(days);
  return (
    <figure className="m-0">
      <div role="group" aria-label={`${sum} contributions in the last year`} className="grid grid-flow-col auto-cols-fr gap-[3px]">
        {weeks.map((w, i) => (
          <div key={i} className="flex min-w-0 flex-col gap-[3px]">
            {w.map((c) => <span key={c.date} role="img" title={`${c.n} on ${c.date}`} aria-label={`${c.n} contributions on ${c.date}`} className={`aspect-square w-full rounded-[2px] ${SHADE[level(c.n)]}`} />)}
          </div>
        ))}
      </div>
      <figcaption className="mt-2 flex items-center justify-end gap-1 text-xs text-muted-foreground">
        Less {SHADE.map((s) => <i key={s} aria-hidden className={`size-2.5 rounded-[2px] ${s}`} />)} More
      </figcaption>
    </figure>
  );
}
