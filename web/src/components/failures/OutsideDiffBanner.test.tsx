import { render, screen } from "@testing-library/react";
import { OutsideDiffBanner } from "./OutsideDiffBanner";
import type { PrFailure } from "../../lib/failures";

const f: PrFailure = { tool: "t", severity: "warning", kind: "lint", message: "far away", fingerprint: "x", line: 90, runNumber: 7, pipeline: "ci", jobId: "j", jobKey: "lint" };

it("renders nothing without findings", () => {
  const { container } = render(<OutsideDiffBanner findings={[]} hidden={0} owner="o" repo="r" />);
  expect(container).toBeEmptyDOMElement();
});
it("counts findings outside the diff plus capped ones, collapsed by default", () => {
  const { container } = render(<OutsideDiffBanner findings={[f]} hidden={2} owner="o" repo="r" />);
  expect(screen.getByText("3 findings outside the changed lines")).toBeInTheDocument();
  expect(container.querySelector("details")).not.toHaveAttribute("open");
  expect(screen.getByText(/2 more annotations/)).toBeInTheDocument();
});
