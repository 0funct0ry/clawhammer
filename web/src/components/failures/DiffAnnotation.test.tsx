import { render, screen } from "@testing-library/react";
import { DiffAnnotation } from "./DiffAnnotation";
import type { PrFailure } from "../../lib/failures";

const f: PrFailure = { tool: "eslint", severity: "error", kind: "lint", rule: "eqeqeq", message: "use ===", fingerprint: "x", first_seen_run: 3, line: 2, log_ref: { job_id: "j", lines: [5, 6] }, runNumber: 7, pipeline: "ci", jobId: "j", jobKey: "lint" };

it("shows severity, rule, message, badge and the log link", () => {
  render(<DiffAnnotation f={f} owner="o" repo="r" />);
  expect(screen.getByRole("note")).toHaveTextContent("eslint · eqeqeq");
  expect(screen.getByText("use ===")).toBeInTheDocument();
  expect(screen.getByText("seen before #3")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "View in log" })).toHaveAttribute("href", "/o/r/runs/7/jobs/j#L5-L6");
});
