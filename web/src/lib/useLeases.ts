import { useCallback, useEffect, useState } from "react";
import { useShowAgents } from "./agentFeatures";
import { api } from "./api";
import { useEvents } from "./useEvents";
import { leasesApi, type Lease } from "./leases";

/**
 * The Repository's Leases (`all` also returns released and expired ones), kept live: it refetches on every
 * `lease.*` Event and whenever the stream re-opens. Nothing is fetched while agent features are off.
 */
export function useLeases(owner: string, repo: string, all = false) {
  const [agents] = useShowAgents();
  const [leases, setLeases] = useState<Lease[]>([]);
  const [loading, setLoading] = useState(agents);
  const [rev, setRev] = useState(0);
  const reload = useCallback(() => setRev((r) => r + 1), []);
  useEffect(() => {
    if (!agents || !owner || !repo) { setLeases([]); setLoading(false); return; }
    let live = true;
    api<Lease[]>("GET", `${leasesApi(owner, repo)}${all ? "?all=true" : ""}`)
      .then((l) => live && setLeases(l ?? []))
      .catch(() => live && setLeases([]))
      .finally(() => live && setLoading(false));
    return () => { live = false; };
  }, [agents, owner, repo, all, rev]);
  useEvents(agents && owner && repo ? { types: ["lease.*"], repo: `${owner}/${repo}` } : null, reload, reload);
  return { leases, loading, reload };
}
