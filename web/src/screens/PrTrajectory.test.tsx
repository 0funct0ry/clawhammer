import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it } from "vitest";
import { setShowAgents } from "../lib/agentFeatures";
import { mockFetch } from "../test-utils/mockFetch";
import type { Trajectory } from "../lib/trajectories";
import { PrTrajectory } from "./PrTrajectory";

afterEach(() => setShowAgents(false));

const traj: Trajectory = { id: "t", agent: "scout", client: "claude-code", summary: { steps: 2, commands: 1, test_iterations: 0, duration_ms: 9000 },
  steps: [{ t: 0, kind: "note", title: "Read issue" }, { t: 9000, kind: "command", title: "go test ./...", data: { exit: 0 } }] };

it("shows the filter, the Expand all toggle and an empty state without a Trajectory", async () => {
  mockFetch({});
  render(<PrTrajectory owner="o" repo="r" number={2} />);
  expect(screen.getByText("No Trajectory")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("radio", { name: "tool call" }));
  expect(screen.getByRole("radio", { name: "tool call" })).toBeChecked();
  await userEvent.click(screen.getByRole("button", { name: "Expand all" }));
  expect(screen.getByRole("button", { name: "Collapse all" })).toBeInTheDocument();
});

it("renders the banner and steps, and filters by kind", async () => {
  mockFetch({});
  render(<PrTrajectory owner="o" repo="r" number={2} trajectory={traj} />);
  expect(screen.getByRole("status")).toHaveTextContent("Uploaded by @scout (claude-code) · 2 steps, 1 commands, 0 test iterations, 9.0 s");
  expect(screen.getAllByRole("listitem")).toHaveLength(2);
  await userEvent.click(screen.getByRole("radio", { name: "command" }));
  expect(screen.getAllByRole("listitem")).toHaveLength(1);
});
