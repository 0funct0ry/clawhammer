import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { PipelineErrors } from "./PipelineErrors";
import type { Diag } from "../../lib/pipelines";

const err: Diag = { file: ".clawhammer/pipeline.toml", severity: "error", code: "job.needs.unknown", pointer: "/jobs/build/needs/0", line: 41, col: 10, message: 'Job "build" needs "tests", which is not defined.', hint: 'Did you mean "test"?' };
const warn: Diag = { file: ".clawhammer/pipeline.toml", severity: "warning", code: "step.empty_run", pointer: "/x", line: 3, col: 1, message: "empty" };

it("shows code, message, hint and file:line:col, and jumps on click", async () => {
  const jump = vi.fn();
  render(<PipelineErrors errors={[err]} onJump={jump} />);
  expect(screen.getByText("1 error in this Pipeline")).toBeInTheDocument();
  expect(screen.getByText("job.needs.unknown")).toBeInTheDocument();
  expect(screen.getByText('Did you mean "test"?')).toBeInTheDocument();
  await userEvent.click(screen.getByText(/41:10/));
  expect(jump).toHaveBeenCalledWith(".clawhammer/pipeline.toml", 41);
});

it("collapses warnings and renders nothing when empty", async () => {
  const { container, rerender } = render(<PipelineErrors errors={[]} />);
  expect(container).toBeEmptyDOMElement();
  rerender(<PipelineErrors errors={[]} warnings={[warn]} />);
  expect(screen.queryByText("step.empty_run")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: /Show 1 warning/ }));
  expect(screen.getByText("empty")).toBeInTheDocument();
});
