import { stateLabel, type ReviewDecision, type ReviewState } from "../lib/reviews";
import { Chip, type Tone } from "./Chip";

const TONE: Record<string, Tone> = { approved: "ok", changes_requested: "err", commented: "bronze", review_requested: "straw", dismissed: "ghost", pending: "ghost" };

/** Badge of a review state or decision: Approved (green), Changes requested (red), Commented, Review requested, Dismissed. Renders nothing for an empty decision. */
export function ReviewStateChip({ state }: { state: ReviewState | ReviewDecision }) {
  if (!state) return null;
  return <Chip tone={TONE[state] ?? "ghost"}>{stateLabel(state)}</Chip>;
}
