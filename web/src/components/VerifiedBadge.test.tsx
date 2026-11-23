import { render, screen } from "@testing-library/react";
import { VerifiedBadge } from "./VerifiedBadge";

it("labels verified and unverified signatures", () => {
  const { rerender } = render(<VerifiedBadge state="verified" />);
  expect(screen.getByText("Verified")).toBeInTheDocument();
  rerender(<VerifiedBadge state="unverified" />);
  expect(screen.getByText("Unverified")).toBeInTheDocument();
});

it("renders nothing for an unsigned commit", () => {
  const { container } = render(<VerifiedBadge />);
  expect(container).toBeEmptyDOMElement();
});
