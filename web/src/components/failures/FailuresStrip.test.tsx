import { render, screen } from "@testing-library/react";
import { FailuresStrip } from "./FailuresStrip";
import type { FailureEntry } from "../../lib/failures";

const e = (o: Partial<FailureEntry>): FailureEntry => ({ tool: "t", severity: "error", kind: "test", message: "m", fingerprint: "f" + Math.random(), ...o });

it("renders nothing without findings", () => {
  const { container } = render(<FailuresStrip entries={[]} />);
  expect(container).toBeEmptyDOMElement();
});
it("lists findings with jump links to their log ranges", () => {
  render(<FailuresStrip entries={[e({ test: "TestA", log_ref: { job_id: "j", lines: [3, 9] }, path: "a.go", line: 2 }), e({ test: "TestB" })]} />);
  expect(screen.getByText("2 failures")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "TestA" })).toHaveAttribute("href", "#L3-L9");
  expect(screen.queryByRole("link", { name: "TestB" })).toBeNull();
});
