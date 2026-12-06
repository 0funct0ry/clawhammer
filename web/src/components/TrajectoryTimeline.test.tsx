import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import type { TrajectoryStep } from "../lib/trajectories";
import { TrajectoryTimeline } from "./TrajectoryTimeline";

const steps: TrajectoryStep[] = [
  { t: 0, kind: "note", title: "Read issue" },
  { t: 4000, kind: "command", title: "go test", data: { exit: 1 } },
  { t: 9000, kind: "thought", title: "secret musing" },
];

it("filters by kind and shows durations from the full list", () => {
  render(<TrajectoryTimeline steps={steps} kind="command" expandAll={false} />);
  expect(screen.getAllByRole("listitem")).toHaveLength(1);
  expect(screen.getByText("go test")).toBeInTheDocument();
  expect(screen.getByText("5.0 s")).toBeInTheDocument();
});

it("expand all opens every step but thoughts", () => {
  const { container } = render(<TrajectoryTimeline steps={steps} kind="all" expandAll />);
  expect(container.querySelectorAll(".stepx.open")).toHaveLength(2);
});

it("says so when no step matches", () => {
  render(<TrajectoryTimeline steps={steps} kind="edit" expandAll={false} />);
  expect(screen.getByText("No steps of this kind")).toBeInTheDocument();
});
