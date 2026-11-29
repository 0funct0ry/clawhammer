import { render, screen } from "@testing-library/react";
import { PlanTree } from "./PlanTree";
import type { Plan } from "../../lib/pipelines";

const base = { pipeline: "ci", stem: "pipeline", event: "push", matched: true };
const job = { check: "c", image: "i", timeout: "1h", steps: 1, key: "k" };

it("lists Jobs with states, needs, reasons and deferred fields", () => {
  const plan: Plan = { ...base, concurrency_group: "ci-main", jobs: [
    { ...job, id: "lint", name: "lint", state: "queued" },
    { ...job, id: "test", name: "test", state: "blocked", needs: ["lint"], deferred: ["env"] },
    { ...job, id: "build", name: "build", state: "skipped", reason: "when is false" },
    { ...job, id: "x", name: "x", state: "blocked", conditional: true, when: "failure()" },
  ] };
  render(<PlanTree plan={plan} />);
  expect(screen.getAllByRole("listitem")).toHaveLength(4);
  expect(screen.getByText("needs lint")).toBeInTheDocument();
  expect(screen.getByText("when is false")).toBeInTheDocument();
  expect(screen.getByText(/deferred until run time: env/)).toBeInTheDocument();
  expect(screen.getByText("failure()")).toBeInTheDocument();
  expect(screen.getByText("ci-main")).toBeInTheDocument();
});

it("explains a non-matching event", () => {
  render(<PlanTree plan={{ ...base, matched: false, reason: "tag v1 does not match `tags`", jobs: [] }} />);
  expect(screen.getByRole("status")).toHaveTextContent("does not trigger the Pipeline");
});
