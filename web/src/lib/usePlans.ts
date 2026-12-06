import { useCallback, useEffect, useState } from "react";
import { useShowAgents } from "./agentFeatures";
import { api } from "./api";
import { plansApi, type Plan } from "./plans";
import { useEvents } from "./useEvents";

/** Plan revisions on an Issue or Pull Request (oldest first), live: refetches on every `plan.*` Event. Nothing is fetched while agent features are off. */
export function usePlans(owner: string, repo: string, number: number) {
  const [agents] = useShowAgents();
  const [plans, setPlans] = useState<Plan[]>([]);
  const [loading, setLoading] = useState(agents);
  const [rev, setRev] = useState(0);
  const reload = useCallback(() => setRev((r) => r + 1), []);
  useEffect(() => {
    if (!agents) { setPlans([]); setLoading(false); return; }
    let live = true;
    api<Plan[]>("GET", plansApi(owner, repo, number))
      .then((p) => live && setPlans(p ?? []))
      .catch(() => live && setPlans([]))
      .finally(() => live && setLoading(false));
    return () => { live = false; };
  }, [agents, owner, repo, number, rev]);
  useEvents(agents ? { types: ["plan.*"], repo: `${owner}/${repo}` } : null, reload, reload);
  return { plans, loading, reload };
}
