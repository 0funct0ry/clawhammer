import { render, screen } from "@testing-library/react";
import { RunStatCards } from "./RunStatCards";

const job = (status: string, conclusion: string) => ({ id: status + conclusion, key: "a", instance_id: "a", name: "a", check: "", attempt: 1, status, conclusion });

it("summarises status, duration and passed Jobs", () => {
  render(<RunStatCards run={{ id: "R", number: 1, pipeline: "ci", pipeline_name: "ci", title: "", trigger: "push", ref: "", sha: "", status: "completed", conclusion: "failure", approval: "none",
    created_at: "", started_at: "2026-01-01T00:00:00Z", completed_at: "2026-01-01T00:01:00Z", jobs: [job("completed", "success"), job("completed", "skipped"), job("completed", "failure")] }} />);
  expect(screen.getByText("failure")).toBeInTheDocument();
  expect(screen.getByText("1m 0s")).toBeInTheDocument();
  expect(screen.getByText("2 of 3 passed")).toBeInTheDocument();
});

it("shows a dash before the Run starts", () => {
  render(<RunStatCards run={{ id: "R", number: 1, pipeline: "ci", pipeline_name: "ci", title: "", trigger: "push", ref: "", sha: "", status: "queued", conclusion: "", approval: "none", created_at: "" }} />);
  expect(screen.getByText("–")).toBeInTheDocument();
  expect(screen.getByText("0 of 0 passed")).toBeInTheDocument();
});

it("adds an Artifacts card once the count is known", () => {
  const run = { id: "R", number: 1, pipeline: "ci", pipeline_name: "ci", title: "", trigger: "push", ref: "", sha: "", status: "completed", conclusion: "success", approval: "none", created_at: "" };
  const { rerender } = render(<RunStatCards run={run} />);
  expect(screen.queryByText("Artifacts")).toBeNull();
  rerender(<RunStatCards run={run} artifacts={2} />);
  expect(screen.getByText("Artifacts")).toBeInTheDocument();
  expect(screen.getByText("2")).toBeInTheDocument();
});
