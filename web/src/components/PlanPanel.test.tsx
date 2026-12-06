import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it } from "vitest";
import { setShowAgents } from "../lib/agentFeatures";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { plan1, plan2 } from "./planFixtures";
import { PlanPanel } from "./PlanPanel";

beforeEach(() => { setShowAgents(true); signInAs({ username: "daniel" }); });
afterEach(() => setShowAgents(false));

it("is absent when agent features are off or there is no Plan", async () => {
  setShowAgents(false);
  mockFetch({});
  const { container, rerender } = render(<PlanPanel owner="o" repo="r" number={42} />);
  expect(container).toBeEmptyDOMElement();
  setShowAgents(true);
  mockFetch({ "GET /api/v1/repos/o/r/issues/42/plans": { body: [] } });
  rerender(<PlanPanel owner="o" repo="r" number={42} />);
  expect(container).toBeEmptyDOMElement();
});

it("shows the latest revision and sends an Approve decision for it", async () => {
  const calls = mockFetch({ "GET /api/v1/repos/o/r/issues/42/plans": { body: [plan1, plan2] }, "POST /api/v1/repos/o/r/issues/42/plans/decision": { body: { ...plan2, status: "approved" } } });
  render(<PlanPanel owner="o" repo="r" number={42} />);
  expect(await screen.findByRole("region", { name: "Plan r2" })).toBeInTheDocument();
  expect(screen.getByText("1 earlier revision")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Approve" }));
  await userEvent.click(within(screen.getByRole("dialog", { name: "Approve Plan" })).getByRole("button", { name: "Approve" }));
  const post = calls.find((c) => c.key === "POST /api/v1/repos/o/r/issues/42/plans/decision");
  expect(JSON.parse(String(post?.init?.body))).toMatchObject({ decision: "approve", revision: 2 });
});
