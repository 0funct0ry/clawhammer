import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { TrajectoryStep } from "./TrajectoryStep";

it("links an edit to its diff and a command to its Run", () => {
  const { rerender } = render(<TrajectoryStep step={{ t: 9000, kind: "edit", title: "modify a.go", data: { path: "a.go" } }} open={false} onToggle={vi.fn()} filesHref="/o/r/pulls/2/files" />);
  expect(screen.getByRole("link", { name: "View diff" })).toHaveAttribute("href", "/o/r/pulls/2/files#file-a.go");
  rerender(<TrajectoryStep step={{ t: 1, kind: "command", title: "go test", data: { run: 7, exit: 1 } }} open={false} onToggle={vi.fn()} runHref={(n) => `/o/r/runs/${n}`} />);
  expect(screen.getByRole("link", { name: "Run #7" })).toHaveAttribute("href", "/o/r/runs/7");
});

it("keeps thoughts collapsed until opened and toggles on click", async () => {
  const onToggle = vi.fn();
  const { rerender } = render(<TrajectoryStep step={{ t: 0, kind: "thought", title: "hmm, maybe" }} open={false} onToggle={onToggle} />);
  expect(screen.getByRole("button", { name: "Thought (collapsed)" })).toHaveAttribute("aria-expanded", "false");
  await userEvent.click(screen.getByRole("button"));
  expect(onToggle).toHaveBeenCalled();
  rerender(<TrajectoryStep step={{ t: 0, kind: "thought", title: "hmm, maybe" }} open onToggle={onToggle} />);
  expect(screen.getAllByText("hmm, maybe").length).toBeGreaterThan(0);
});
