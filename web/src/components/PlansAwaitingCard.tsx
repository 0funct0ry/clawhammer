import { Link } from "../router/Link";
import { useShowAgents } from "../lib/agentFeatures";
import { useAwaitingPlans } from "../lib/useAwaitingPlans";
import { Card } from "./ui/Card";
import { CardContent } from "./ui/CardContent";
import { CardHeader } from "./ui/CardHeader";
import { CardTitle } from "./ui/CardTitle";
import { EmptyState } from "./ui/EmptyState";

/**
 * Home card "Plans awaiting your decision": proposed Plans on Repositories the User can write to, each linking to its
 * Issue to review. Renders nothing while agent features are off; live on `plan.*` Events.
 */
export function PlansAwaitingCard() {
  const [agents] = useShowAgents();
  const { items } = useAwaitingPlans();
  if (!agents) return null;
  return (
    <Card><CardHeader><CardTitle>Plans awaiting your decision</CardTitle></CardHeader><CardContent>
      {items.length === 0 ? <EmptyState icon="bot" title="No Plans awaiting a decision" /> : (
        <ul className="m-0 grid list-none gap-2 p-0">{items.map(({ plan, owner, repo, title }) => (
          <li key={plan.id} className="flex items-center justify-between gap-3">
            <span className="min-w-0"><Link to={`/${owner}/${repo}/issues/${plan.number}`}>{owner}/{repo}#{plan.number} {title}</Link>
              <span className="hint block">Plan r{plan.revision} by @{plan.author}: {plan.doc.summary}</span></span>
            <Link to={`/${owner}/${repo}/issues/${plan.number}`} className="btn sm pri">Review</Link>
          </li>))}
        </ul>)}
    </CardContent></Card>
  );
}
