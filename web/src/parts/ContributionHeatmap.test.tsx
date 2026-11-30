import { render, screen } from "@testing-library/react";
import { ContributionHeatmap } from "./ContributionHeatmap";

it("shades days by their total and sums the year", () => {
  render(<ContributionHeatmap today="2026-11-27" days={[{ date: "2026-11-26", Commits: 0, Issues: 2, Pulls: 1, Reviews: 1 }]} />);
  expect(screen.getByLabelText("4 contributions on 2026-11-26")).toHaveClass("bg-[color-mix(in_srgb,var(--primary)_55%,var(--muted))]");
  expect(screen.getByLabelText("0 contributions on 2026-11-27")).toHaveClass("bg-muted");
  expect(screen.getByRole("group", { name: "4 contributions in the last year" })).toBeInTheDocument();
  expect(screen.getByText(/Less/)).toBeInTheDocument();
});
