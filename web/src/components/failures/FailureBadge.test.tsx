import { render, screen } from "@testing-library/react";
import { FailureBadge } from "./FailureBadge";

it("shows new for a finding first seen in this Run", () => {
  render(<FailureBadge firstSeenRun={318} runNumber={318} />);
  expect(screen.getByText("new")).toBeInTheDocument();
});
it("shows the earlier Run for a repeated finding", () => {
  render(<FailureBadge firstSeenRun={312} runNumber={318} />);
  expect(screen.getByText("seen before #312")).toBeInTheDocument();
});
