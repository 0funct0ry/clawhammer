import { render, screen } from "@testing-library/react";
import { FailureItem } from "./FailureItem";
import type { FlatFailure } from "../../lib/failures";

const f: FlatFailure = { tool: "go-test", severity: "error", kind: "test", test: "TestA/x", path: "a/b_test.go", line: 8, message: "<b>boom</b>", fingerprint: "go-test:TestA/x",
  first_seen_run: 312, log_ref: { job_id: "j1", lines: [4, 9] }, jobKey: "test", jobId: "j1", matrix: { go: "1.23" }, excerpt: "out" };

it("renders the finding with links, badge and escaped message", () => {
  render(<ul><FailureItem f={f} runNumber={318} owner="o" repo="r" sha="abc" /></ul>);
  expect(screen.getByText("TestA/x")).toBeInTheDocument();
  expect(screen.getByText("<b>boom</b>")).toBeInTheDocument();
  expect(screen.getByText("seen before #312")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "View in log" })).toHaveAttribute("href", "/o/r/runs/318/jobs/j1#L4-L9");
  expect(screen.getByRole("link", { name: "Open file" })).toHaveAttribute("href", "/o/r/blob/abc/a/b_test.go#L8");
  expect(screen.getByText("test 1.23")).toBeInTheDocument();
});
it("omits links a finding cannot support", () => {
  render(<ul><FailureItem f={{ ...f, path: undefined, log_ref: undefined }} runNumber={318} owner="o" repo="r" sha="abc" /></ul>);
  expect(screen.queryByRole("link")).toBeNull();
});
