import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { JobNode } from "./JobNode";

const node = { key: "test", name: "test", image: "golang:1.23", needs: [], matrix_size: 2, steps: 1, depth: 0 };

it("shows the matrix badge and selects on click and Enter", async () => {
  const pick = vi.fn();
  render(<svg><JobNode node={node} x={0} y={0} onSelect={pick} /></svg>);
  expect(screen.getByText("×2")).toBeInTheDocument();
  const b = screen.getByRole("button", { name: /Job test, 2 instances/ });
  await userEvent.click(b);
  b.focus();
  await userEvent.keyboard("{Enter}");
  expect(pick).toHaveBeenCalledTimes(2);
  expect(pick).toHaveBeenCalledWith("test");
});

it("labels skipped and conditional Jobs", () => {
  const { rerender } = render(<svg><JobNode node={{ ...node, matrix_size: 1 }} x={0} y={0} state="skipped" onSelect={() => {}} /></svg>);
  expect(screen.getByRole("button", { name: /skipped/ })).toHaveAttribute("data-state", "skipped");
  rerender(<svg><JobNode node={{ ...node, matrix_size: 1 }} x={0} y={0} conditional onSelect={() => {}} /></svg>);
  expect(screen.getByRole("button", { name: /conditional/ })).toBeInTheDocument();
});
