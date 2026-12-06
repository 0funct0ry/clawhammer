import { useCallback, useEffect, useState } from "react";
import { useShowAgents } from "./agentFeatures";
import { api } from "./api";
import type { AwaitingPlan } from "./plans";
import { useEvents } from "./useEvents";

/** Plans awaiting the signed-in User's decision across their Repositories, live on `plan.*` Events. Empty while agent features are off. */
export function useAwaitingPlans() {
  const [agents] = useShowAgents();
  const [items, setItems] = useState<AwaitingPlan[]>([]);
  const [loading, setLoading] = useState(agents);
  const [rev, setRev] = useState(0);
  const reload = useCallback(() => setRev((r) => r + 1), []);
  useEffect(() => {
    if (!agents) { setItems([]); setLoading(false); return; }
    let live = true;
    api<AwaitingPlan[]>("GET", "/plans/awaiting")
      .then((p) => live && setItems(p ?? []))
      .catch(() => live && setItems([]))
      .finally(() => live && setLoading(false));
    return () => { live = false; };
  }, [agents, rev]);
  useEvents(agents ? { types: ["plan.*"] } : null, reload, reload);
  return { items, loading, reload };
}
