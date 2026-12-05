import { Box } from "../Box";
import { Gauge } from "../Gauge";
import { QUOTA_LABELS } from "../../lib/policy";
import { useApiGet } from "../../lib/useApiGet";

interface Row { name: string; used: number; limit: number; window: string }

/** Quota gauges for an Agent (API calls, pushes, Runner minutes, concurrent Runs, open Pull Requests) with the tier; a limit of 0 reads "unlimited". */
export function QuotaGauges({ slug }: { slug: string }) {
  const r = useApiGet<{ tier: string; quota: Row[] }>(`/agents/${encodeURIComponent(slug)}/quota`);
  if (!r.data) return null;
  return (
    <Box title="Quotas" right={`tier ${r.data.tier}`}>
      <div className="grid gap-3 px-3 pb-3">
        {r.data.quota.map((q) => (
          <div key={q.name}>
            <div className="flex justify-between text-[13px]"><span>{QUOTA_LABELS[q.name] ?? q.name}</span><span className="text-muted-foreground">{q.used} / {q.limit || "unlimited"}</span></div>
            {q.limit > 0 && <Gauge value={q.used} max={q.limit} thresholds />}
          </div>
        ))}
      </div>
    </Box>
  );
}
