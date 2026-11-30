import { Badge, type BadgeVariant } from "../ui/Badge";
import { formatBytes, type CacheResultJson } from "../../lib/artifacts";

const variant: Record<CacheResultJson["result"], BadgeVariant> = { hit: "success", partial: "info", miss: "secondary", error: "destructive", skipped: "outline" };

/** Per-Job cache outcomes as chips: hit (exact key), partial (restore key), miss, error or skipped, with the matched key and size in the tooltip. Renders nothing without results. */
export function CacheChips({ results }: { results: CacheResultJson[] }) {
  if (results.length === 0) return null;
  return (
    <div aria-label="Caches" className="flex flex-wrap items-center gap-2 text-xs">
      <span className="text-muted-foreground">Caches</span>
      {results.map((r) => (
        <Badge key={r.key} variant={variant[r.result]} title={[r.matched_key && `matched ${r.matched_key}`, r.size_bytes ? formatBytes(r.size_bytes) : ""].filter(Boolean).join(", ") || undefined}>
          {r.key} · {r.result}
        </Badge>
      ))}
    </div>
  );
}
