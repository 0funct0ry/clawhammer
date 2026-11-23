import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { CommitBars } from "./CommitBars";

describe("CommitBars", () => {
  it("scales bars to the busiest bucket and exposes a text alternative", () => {
    render(<CommitBars items={[{ date: "2026-11-20", commits: 2 }, { date: "2026-11-21", commits: 4 }, { date: "2026-11-22", commits: 0 }]} />);
    expect(screen.getByRole("img")).toHaveAccessibleName(/6 in total/);
    const bars = screen.getAllByTestId("bar");
    expect(bars[1]).toHaveStyle({ height: "100%" });
    expect(bars[0]).toHaveStyle({ height: "50%" });
    expect(screen.getByTitle("2026-11-21: 4 commits")).toBeInTheDocument();
  });
});
