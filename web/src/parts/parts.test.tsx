import { act, render, screen } from "@testing-library/react";
import { Router } from "../router/Router";
import { setShowAgents } from "../lib/agentFeatures";
import { RepoHead } from "./RepoHead";
import { Ev } from "./Ev";
import { Comment } from "./Comment";
import { PlanCard } from "./PlanCard";
import { LeaseCard } from "./LeaseCard";

describe("RepoHead", () => {
  it("shows crumbs, visibility and hides Leases when agents are off", () => {
    setShowAgents(false);
    render(<Router><RepoHead owner="northwind" repo="atlas-api" tab="issues" /></Router>);
    expect(screen.getByText("private")).toHaveClass("chip");
    expect(screen.getByRole("tab", { name: /Issues/ })).toHaveClass("on");
    expect(screen.queryByRole("tab", { name: /Leases/ })).toBeNull();
    setShowAgents(true);
  });
});

it("Ev and Comment render mockup structure", () => {
  const { container } = render(<><Ev icon="👤">assigned</Ev><Comment head="Tom">body</Comment></>);
  expect(container.querySelector(".ev .ic")).toHaveTextContent("👤");
  expect(container.querySelector(".comment .bd")).toHaveTextContent("body");
});

it("PlanCard lists files with change kinds", () => {
  const { container } = render(<PlanCard />);
  expect(container.querySelectorAll(".chg")).toHaveLength(3);
  expect(screen.getByText("Approved by Daniel Brooks")).toBeInTheDocument();
});

it("LeaseCard counts down", () => {
  vi.useFakeTimers();
  render(<LeaseCard i={0} />);
  const before = screen.getByTestId("lease-left").textContent;
  act(() => { vi.advanceTimersByTime(2000); });
  expect(screen.getByTestId("lease-left").textContent).not.toBe(before);
  vi.useRealTimers();
});
