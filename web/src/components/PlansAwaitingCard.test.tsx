import { render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it } from "vitest";
import { setShowAgents } from "../lib/agentFeatures";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { plan2 } from "./planFixtures";
import { PlansAwaitingCard } from "./PlansAwaitingCard";

beforeEach(() => { setShowAgents(true); signInAs(); });
afterEach(() => setShowAgents(false));

it("is absent when agent features are off", () => {
  setShowAgents(false);
  mockFetch({});
  const { container } = render(<PlansAwaitingCard />);
  expect(container).toBeEmptyDOMElement();
});

it("shows an empty state, or the proposed Plans with a Review link", async () => {
  mockFetch({ "GET /api/v1/plans/awaiting": { body: [] } });
  const { unmount } = render(<PlansAwaitingCard />);
  expect(await screen.findByText("No Plans awaiting a decision")).toBeInTheDocument();
  unmount();
  mockFetch({ "GET /api/v1/plans/awaiting": { body: [{ plan: plan2, owner: "o", repo: "r", title: "retry is flaky" }] } });
  render(<PlansAwaitingCard />);
  expect(await screen.findByText(/o\/r#42 retry is flaky/)).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Review" })).toHaveAttribute("href", "/o/r/issues/42");
});
