import { Chip } from "./Chip";
import { StatusIcon } from "./StatusIcon";
import { pullState, type PullState } from "../lib/pulls";
import type { Issue } from "../lib/issues";

const LABEL: Record<PullState, string> = { open: "Open", draft: "Draft", merged: "Merged", closed: "Closed" };
const TONE: Record<PullState, "ok" | "ghost" | "violet" | "err"> = { open: "ok", draft: "ghost", merged: "violet", closed: "err" };

/** State badge of a Pull Request: icon plus Open, Draft, Merged or Closed, derived from the Issue row and its `pull` half. */
export function PullStateChip({ issue }: { issue: Pick<Issue, "state" | "pull"> }) {
  const s = pullState(issue);
  return <Chip tone={TONE[s]}><StatusIcon s={s === "draft" ? "draft" : s === "open" ? "pr" : "skip"} /> {LABEL[s]}</Chip>;
}
