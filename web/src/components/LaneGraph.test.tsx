import { render } from "@testing-library/react";
import { LaneGraph } from "./LaneGraph";

it("draws a dot and an edge per lane transition", () => {
  const { container } = render(<LaneGraph graph={{ col: 1, cols: 2, edges: [{ from: 1, to: 1 }, { from: 0, to: 0 }] }} />);
  expect(container.querySelectorAll("circle")).toHaveLength(1);
  expect(container.querySelectorAll("path").length).toBe(3);
});

it("renders an empty placeholder without graph data and a violet dot for agents", () => {
  const { container, rerender } = render(<LaneGraph />);
  expect(container.querySelector("circle")).toBeNull();
  rerender(<LaneGraph graph={{ col: 0, cols: 1, edges: [] }} agent />);
  expect(container.querySelector("circle")).toHaveAttribute("stroke", "var(--violet)");
});
