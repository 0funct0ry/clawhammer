import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { ArchivedBanner } from "./ArchivedBanner";

it("shows the read-only banner only when archived", () => {
  const { rerender } = render(<ArchivedBanner archived at="2026-01-02T00:00:00Z" />);
  expect(screen.getByText("This Repository is archived")).toBeInTheDocument();
  expect(screen.getByText(/read-only/)).toBeInTheDocument();
  rerender(<ArchivedBanner archived={false} />);
  expect(screen.queryByText("This Repository is archived")).toBeNull();
});
