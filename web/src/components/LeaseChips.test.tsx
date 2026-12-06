import { render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it } from "vitest";
import { setShowAgents } from "../lib/agentFeatures";
import { mockFetch } from "../test-utils/mockFetch";
import { LeaseChips } from "./LeaseChips";

const lease = (target_kind: string, target: string, holder: string) => ({ id: `${target_kind}${target}`, repo_id: "r", holder_id: "h", holder, target_kind, target, acquired_at: "", expires_at: "2099-01-01T00:00:00Z", renew_count: 0 });

beforeEach(() => setShowAgents(true));
afterEach(() => setShowAgents(false));

it("shows only the active Leases on the given targets", async () => {
  mockFetch({ "GET /api/v1/repos/o/r/leases": { body: [lease("branch", "fix/retry", "scout"), lease("branch", "other", "fixer"), lease("issue", "42", "scout")] } });
  render(<LeaseChips owner="o" repo="r" kind="branch" targets={["fix/retry"]} />);
  expect(await screen.findByText(/leased by @scout/)).toBeInTheDocument();
  expect(screen.queryByText(/@fixer/)).toBeNull();
});

it("renders nothing with agent features off", () => {
  setShowAgents(false);
  mockFetch({});
  const { container } = render(<LeaseChips owner="o" repo="r" kind="issue" targets={["42"]} />);
  expect(container).toBeEmptyDOMElement();
});
