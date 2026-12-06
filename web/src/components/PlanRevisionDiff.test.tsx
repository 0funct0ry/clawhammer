import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { PlanRevisionDiff } from "./PlanRevisionDiff";
import { plan1, plan2 } from "./planFixtures";

it("lists removed and changed files and the lines delta", () => {
  render(<PlanRevisionDiff from={plan1.doc} to={plan2.doc} fromRevision={1} toRevision={2} />);
  expect(screen.getByRole("group", { name: "Changes from r1 to r2" })).toBeInTheDocument();
  expect(screen.getByText("extra.go")).toBeInTheDocument();
  expect(screen.getByText("removed")).toBeInTheDocument();
  expect(screen.getByText("changed")).toBeInTheDocument();
  expect(screen.getByText("Estimated lines -28")).toBeInTheDocument();
});

it("says so when nothing changed", () => {
  render(<PlanRevisionDiff from={plan2.doc} to={plan2.doc} fromRevision={2} toRevision={3} />);
  expect(screen.getByText("No changes")).toBeInTheDocument();
});
