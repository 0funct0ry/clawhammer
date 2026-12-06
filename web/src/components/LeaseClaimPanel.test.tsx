import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it } from "vitest";
import { setShowAgents } from "../lib/agentFeatures";
import { signInAs } from "../test-utils/session";
import { mockFetch } from "../test-utils/mockFetch";
import { LeaseClaimPanel } from "./LeaseClaimPanel";

const held = { id: "L1", repo_id: "r", holder_id: "h", holder: "scout", target_kind: "issue", target: "42", purpose: "investigate", acquired_at: "", expires_at: "2099-01-01T00:00:00Z", renew_count: 0 };

beforeEach(() => { setShowAgents(true); signInAs({ username: "daniel" }); });
afterEach(() => setShowAgents(false));

it("is absent when agent features are off", () => {
  setShowAgents(false);
  mockFetch({});
  const { container } = render(<LeaseClaimPanel owner="o" repo="r" number={42} />);
  expect(container).toBeEmptyDOMElement();
});

it("claims an unleased Issue", async () => {
  const calls = mockFetch({ "GET /api/v1/repos/o/r/leases": { body: [] }, "POST /api/v1/repos/o/r/leases": { status: 201, body: held } });
  render(<LeaseClaimPanel owner="o" repo="r" number={42} />);
  await userEvent.click(await screen.findByRole("button", { name: "Claim Lease" }));
  const post = calls.find((c) => c.key === "POST /api/v1/repos/o/r/leases");
  expect(JSON.parse(String(post?.init?.body))).toEqual({ kind: "issue", target: "42" });
});

it("shows the holder and offers Break to someone else, Release to the holder", async () => {
  mockFetch({ "GET /api/v1/repos/o/r/leases": { body: [held] } });
  const { unmount } = render(<LeaseClaimPanel owner="o" repo="r" number={42} />);
  expect(await screen.findByText(/leased by @scout/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Break Lease…" }));
  expect(screen.getByRole("dialog", { name: "Break Lease" })).toBeInTheDocument();
  unmount();
  signInAs({ username: "scout" });
  render(<LeaseClaimPanel owner="o" repo="r" number={42} />);
  expect(await screen.findByRole("button", { name: "Release Lease" })).toBeInTheDocument();
});
