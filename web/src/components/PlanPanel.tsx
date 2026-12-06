import { useState } from "react";
import { useShowAgents } from "../lib/agentFeatures";
import { api, ApiError } from "../lib/api";
import { plansApi, type PlanDecision } from "../lib/plans";
import { useUser } from "../lib/session";
import { usePlans } from "../lib/usePlans";
import { PlanCard } from "./PlanCard";
import { PlanDecisionDialog } from "./PlanDecisionDialog";
import { toast } from "./toastBus";

/**
 * Plan section of an Issue or Pull Request: the latest Plan revision as a card (with "Compare with rN" against the previous
 * one) and decision buttons for signed-in Users; earlier revisions are listed collapsed. Renders nothing when agent
 * features are off or no Plan was proposed. Decisions go through `PlanDecisionDialog`; the server enforces write access.
 */
export function PlanPanel({ owner, repo, number }: { owner: string; repo: string; number: number }) {
  const [agents] = useShowAgents();
  const user = useUser();
  const { plans, reload } = usePlans(owner, repo, number);
  const [deciding, setDeciding] = useState<PlanDecision | null>(null);
  if (!agents || plans.length === 0) return null;
  const latest = plans[plans.length - 1];
  const prev = plans.length > 1 ? plans[plans.length - 2] : undefined;
  const submit = async (note: string) => {
    try {
      await api("POST", `${plansApi(owner, repo, number)}/decision`, { decision: deciding, note, revision: latest.revision });
    } catch (e) { throw new Error(e instanceof ApiError ? e.message : "Could not record the decision."); }
    toast("Decision recorded");
    reload();
  };
  return (
    <div>
      <PlanCard plan={latest} prev={prev} onDecide={user && user.username !== latest.author ? setDeciding : undefined} />
      {plans.length > 1 && <details className="hint"><summary>{plans.length - 1} earlier revision{plans.length === 2 ? "" : "s"}</summary>
        {plans.slice(0, -1).reverse().map((p) => <PlanCard key={p.id} plan={p} />)}</details>}
      <PlanDecisionDialog decision={deciding} revision={latest.revision} onClose={() => setDeciding(null)} onSubmit={submit} />
    </div>
  );
}
