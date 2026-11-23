import { render, screen } from "@testing-library/react";
import { ReviewStateChip } from "./ReviewStateChip";

it.each([["approved", "Approved", "ok"], ["changes_requested", "Changes requested", "err"], ["review_requested", "Review requested", "straw"]] as const)("renders %s", (s, label, tone) => {
  render(<ReviewStateChip state={s} />);
  expect(screen.getByText(label)).toHaveClass(tone);
});

it("renders nothing without a decision", () => {
  const { container } = render(<ReviewStateChip state="" />);
  expect(container).toBeEmptyDOMElement();
});
