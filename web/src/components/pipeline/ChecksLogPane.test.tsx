import { render, screen } from "@testing-library/react";
import { mockFetch } from "../../test-utils/mockFetch";
import { ChecksLogPane } from "./ChecksLogPane";

it("shows the log of a finished Job", async () => {
  mockFetch({ "GET /api/v1/jobs/J1/logs": { body: { lines: [{ n: 1, step: 0, ts: "", stream: "stdout", text: "hello" }], next: 1, complete: true } } });
  render(<ChecksLogPane job={{ id: "J1", key: "a", instance_id: "a", name: "a", check: "", attempt: 1, status: "completed", conclusion: "failure",
    steps: [{ idx: 0, name: "s", status: "completed", conclusion: "failure" }] }} />);
  expect(await screen.findByText("hello")).toBeInTheDocument();
});
