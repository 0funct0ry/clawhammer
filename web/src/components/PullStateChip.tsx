import { Icon } from "../icons/Icon";
import { pullState, type PullState } from "../lib/pulls";
import type { Issue } from "../lib/issues";

const LABEL: Record<PullState, string> = { open: "Open", draft: "Draft", merged: "Merged", closed: "Closed" };

/** State badge of a Pull Request: icon plus Open, Draft, Merged or Closed, derived from the Issue row and its `pull` half. */
export function PullStateChip({ issue }: { issue: Pick<Issue, "state" | "pull"> }) {
  const s = pullState(issue);
  return <span className={`state ${s}`}><Icon name={s === "merged" ? "merge" : "pr"} size={14} />{LABEL[s]}</span>;
}
