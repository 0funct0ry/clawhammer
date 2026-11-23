import { render, screen } from "@testing-library/react";
import { PullStateChip } from "./PullStateChip";

const base = { state: "open" as const, pull: { is_draft: false, merged_at: null } as never };

it.each([
  [base, "Open"],
  [{ ...base, pull: { is_draft: true, merged_at: null } as never }, "Draft"],
  [{ state: "closed" as const, pull: { is_draft: false, merged_at: "2026-01-01T00:00:00Z" } as never }, "Merged"],
  [{ state: "closed" as const, pull: { is_draft: false, merged_at: null } as never }, "Closed"],
])("renders the state label", (issue, label) => {
  render(<PullStateChip issue={issue} />);
  expect(screen.getByText(label)).toBeInTheDocument();
});
