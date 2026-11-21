import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Dialog } from "./Dialog";

it("renders when open and closes on Escape", async () => {
  const close = vi.fn();
  const { rerender } = render(<Dialog open={false} title="T" onClose={close}>body</Dialog>);
  expect(screen.queryByRole("dialog")).toBeNull();
  rerender(<Dialog open title="T" onClose={close}>body</Dialog>);
  expect(screen.getByRole("dialog", { name: "T" })).toHaveClass("sheet");
  await userEvent.keyboard("{Escape}");
  expect(close).toHaveBeenCalled();
});
