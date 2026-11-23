export interface LangStat { name: string; bytes: number }

const colors = ["#3178c6", "#00add8", "#f1e05a", "#e34c26", "#3572a5", "#89e051", "#b07219", "#a97bff", "#cf9d3a", "#888888"];

/**
 * Stacked bar of language shares with a legend ("Go 71.2%"). Shares are computed from bytes; the first nine languages get
 * their own colour and the rest are grouped as "Other". Renders nothing when there are no languages.
 */
export function LanguagesBar({ languages }: { languages: LangStat[] }) {
  const total = languages.reduce((n, l) => n + l.bytes, 0);
  if (total === 0) return null;
  const top = languages.slice(0, 9);
  const rest = languages.slice(9).reduce((n, l) => n + l.bytes, 0);
  const items = rest > 0 ? [...top, { name: "Other", bytes: rest }] : top;
  const pct = (b: number) => (b / total) * 100;
  return (
    <div>
      <div role="img" aria-label={`Languages: ${items.map((l) => `${l.name} ${pct(l.bytes).toFixed(1)}%`).join(", ")}`} className="flex h-2 overflow-hidden rounded-full bg-muted">
        {items.map((l, i) => <span key={l.name} style={{ width: `${pct(l.bytes)}%`, background: colors[i] }} />)}
      </div>
      <ul className="m-0 mt-2 flex list-none flex-wrap gap-x-3 gap-y-1 p-0 text-xs">
        {items.map((l, i) => <li key={l.name} className="flex items-center gap-1.5"><span aria-hidden className="size-2 rounded-full" style={{ background: colors[i] }} /><b>{l.name}</b><span className="text-muted-foreground">{pct(l.bytes).toFixed(1)}%</span></li>)}
      </ul>
    </div>
  );
}
