import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { PlanCard } from "./PlanCard";
import { plan1, plan2 } from "./planFixtures";

it("shows files with change kinds, tests, risks and the scope footer", () => {
  const { container } = render(<PlanCard plan={plan2} />);
  expect(container.querySelectorAll(".chg")).toHaveLength(1);
  expect(screen.getByText("Awaiting decision")).toBeInTheDocument();
  expect(screen.getByText("go test ./...")).toBeInTheDocument();
  expect(screen.getByText("callers")).toBeInTheDocument();
  expect(screen.getByText("plan.scope")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Approve" })).not.toBeInTheDocument();
});

it("offers decisions while proposed and compares with the previous revision", async () => {
  const onDecide = vi.fn();
  render(<PlanCard plan={plan2} prev={plan1} onDecide={onDecide} />);
  await userEvent.click(screen.getByRole("button", { name: "Request changes" }));
  expect(onDecide).toHaveBeenCalledWith("request_changes");
  await userEvent.click(screen.getByRole("button", { name: "Compare with r1" }));
  expect(screen.getByRole("group", { name: "Changes from r1 to r2" })).toBeInTheDocument();
});

it("hides decisions on a decided revision and shows its note", () => {
  render(<PlanCard plan={plan1} onDecide={vi.fn()} />);
  expect(screen.queryByRole("button", { name: "Approve" })).not.toBeInTheDocument();
  expect(screen.getByText("drop extra.go")).toBeInTheDocument();
});
