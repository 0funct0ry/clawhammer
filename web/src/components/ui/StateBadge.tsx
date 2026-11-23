import { Icon } from "../../icons/Icon";
import { Badge } from "./Badge";

export type IssueState = "Open" | "Closed" | "Merged" | "Draft";
const map = { Open: ["success", "issue"], Closed: ["destructive", "issueClosed"], Merged: ["agent", "merge"], Draft: ["secondary", "pr"] } as const;

/** Large state pill for an Issue or Pull Request header: Open, Closed, Merged or Draft, with the matching icon. */
export function StateBadge({ state }: { state: IssueState }) {
  const [variant, icon] = map[state];
  return <Badge variant={variant} className="px-2.5 py-1 text-xs"><Icon name={icon} size={12} />{state}</Badge>;
}
