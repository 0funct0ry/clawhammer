import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { TrajectorySummaryChip } from "./TrajectorySummaryChip";

it("renders the summary line", () => {
  render(<TrajectorySummaryChip summary={{ steps: 34, commands: 6, test_iterations: 2, duration_ms: 252000 }} />);
  expect(screen.getByText("34 steps, 6 commands, 2 test iterations, 4 m 12 s")).toBeInTheDocument();
});
