import { useState } from "react";
import { api } from "../../lib/api";
import { repoApi } from "../../lib/browse";
import { errorText } from "../../lib/errorText";
import type { RunReleaseJson } from "../../lib/releases";
import { useApiGet } from "../../lib/useApiGet";
import { Badge } from "../ui/Badge";
import { Button } from "../ui/Button";
import { Card } from "../ui/Card";

/**
 * The "Release" card of a finished tag Run: the outcome of attaching its `release.assets` (attached count, a failure
 * message with Retry for writers, or a skipped note) and a link to the Release. Renders nothing when the Run has no
 * release outcome (404) or while it is still running (`done` false).
 */
export function RunReleaseCard({ owner, repo, n, done, canWrite }: { owner: string; repo: string; n: number | string; done: boolean; canWrite: boolean }) {
  const [tick, setTick] = useState(0);
  const [err, setErr] = useState("");
  const path = `${repoApi(owner, repo)}/runs/${n}/release`;
  const s = useApiGet<RunReleaseJson>(done ? `${path}?v=${tick}` : null);
  const r = s.data;
  if (!r) return null;
  const retry = async () => {
    setErr("");
    try { await api("POST", `${path}/retry`); setTick((t) => t + 1); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Card className="p-4" role="region" aria-label="Release">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="m-0 flex-1 text-sm font-semibold">Release</h3>
        <Badge variant={r.status === "ok" ? "success" : r.status === "failed" ? "destructive" : "secondary"}>{r.status}</Badge>
        {r.release && <a href={r.release.html_url} className="text-[13px]">{r.release.tag}{r.release.draft ? " (draft)" : ""}</a>}
        {r.status === "failed" && canWrite && <Button size="sm" variant="outline" onClick={() => void retry()}>Retry</Button>}
      </div>
      <p className="m-0 mt-1 text-[13px] text-muted-foreground">{r.status === "ok" ? `${r.assets_attached} asset(s) attached.` : r.message}</p>
      {err && <p role="alert" className="m-0 text-[13px] text-destructive">{err}</p>}
    </Card>
  );
}
