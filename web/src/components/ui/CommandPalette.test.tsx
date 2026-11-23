import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { CommandPalette, type PaletteCommand } from "./CommandPalette";

const mk = (run = vi.fn()): PaletteCommand[] => [
  { id: "1", group: "Go", label: "Go to Issues", run }, { id: "2", group: "Go", label: "Go to Pull Requests", run },
  { id: "3", group: "Action", label: "New Repository", hint: "N", run },
];

it("renders nothing closed; groups results when open and focuses the input", () => {
  const { rerender } = render(<CommandPalette open={false} commands={mk()} onClose={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
  rerender(<CommandPalette open commands={mk()} onClose={() => {}} />);
  expect(screen.getByRole("combobox", { name: "Command" })).toHaveFocus();
  expect(screen.getAllByRole("option")).toHaveLength(3);
  expect(screen.getByText("Action")).toBeInTheDocument();
});
it("filters, moves with arrows and runs on Enter, then closes", async () => {
  const run = vi.fn(), close = vi.fn();
  render(<CommandPalette open commands={mk(run)} onClose={close} />);
  await userEvent.type(screen.getByRole("combobox"), "go to");
  expect(screen.getAllByRole("option")).toHaveLength(2);
  await userEvent.keyboard("{ArrowDown}{Enter}");
  expect(run).toHaveBeenCalledTimes(1);
  expect(close).toHaveBeenCalled();
});
it("Esc closes; empty state shows", async () => {
  const close = vi.fn();
  render(<CommandPalette open commands={mk()} onClose={close} />);
  await userEvent.type(screen.getByRole("combobox"), "zzz");
  expect(screen.getByText(/No matches/)).toBeInTheDocument();
  await userEvent.keyboard("{Escape}");
  expect(close).toHaveBeenCalled();
});
