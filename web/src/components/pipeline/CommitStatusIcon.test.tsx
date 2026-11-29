import { render, screen } from "@testing-library/react";
import { CommitStatusIcon } from "./CommitStatusIcon";

it("renders nothing without a status", () => {
  const { container } = render(<CommitStatusIcon />);
  expect(container).toBeEmptyDOMElement();
});

it("maps states to glyphs and tooltips", () => {
  const { rerender } = render(<CommitStatusIcon state="failure" title="Pipeline invalid: 1 error in ci.yaml" />);
  expect(screen.getByTitle("Pipeline invalid: 1 error in ci.yaml")).toBeInTheDocument();
  expect(screen.getByRole("img", { name: "err" })).toBeInTheDocument();
  rerender(<CommitStatusIcon state="success" />);
  expect(screen.getByRole("img", { name: "ok" })).toBeInTheDocument();
  rerender(<CommitStatusIcon state="pending" />);
  expect(screen.getByRole("img", { name: "q" })).toBeInTheDocument();
});
