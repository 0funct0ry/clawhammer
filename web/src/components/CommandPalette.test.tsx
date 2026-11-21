import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { CommandPalette } from "./CommandPalette";

it("groups, filters and runs a command with Enter", async () => {
  const run = vi.fn();
  const close = vi.fn();
  render(<CommandPalette open onClose={close} commands={[{ id: "a", group: "Go", label: "Issues", run }, { id: "b", group: "Jump", label: "ci #318", run: () => {} }]} />);
  expect(screen.getByText("Go")).toHaveClass("grp");
  await userEvent.type(screen.getByLabelText("Command"), "issues{Enter}");
  expect(run).toHaveBeenCalled();
  expect(close).toHaveBeenCalled();
});

it("shows the empty message", async () => {
  render(<CommandPalette open onClose={() => {}} commands={[]} />);
  expect(screen.getByText(/No matches/)).toBeInTheDocument();
});
