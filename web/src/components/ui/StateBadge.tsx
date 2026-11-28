import { Icon } from "../../icons/Icon";

export type IssueState = "Open" | "Closed" | "Merged" | "Draft";
const map = { Open: ["open", "issue"], Closed: ["closed", "issueClosed"], Merged: ["merged", "merge"], Draft: ["draft", "pr"] } as const;

/** Large state pill for an Issue or Pull Request header: Open, Closed, Merged or Draft, with the matching icon. */
export function StateBadge({ state }: { state: IssueState }) {
  const [variant, icon] = map[state];
  return <span className={`state ${variant}`}><Icon name={icon} size={14} />{state}</span>;
}
