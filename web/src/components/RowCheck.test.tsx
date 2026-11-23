import { fireEvent, render, screen } from "@testing-library/react";
import { RowCheck } from "./RowCheck";

it("shows its state and toggles with Space", () => {
  const fn = vi.fn();
  const { rerender } = render(<RowCheck checked={false} onToggle={fn} label="Select #1" />);
  const c = screen.getByRole("checkbox", { name: "Select #1" });
  expect(c).toHaveAttribute("aria-checked", "false");
  fireEvent.keyDown(c, { key: " " });
  expect(fn).toHaveBeenCalledTimes(1);
  rerender(<RowCheck checked onToggle={fn} label="Select #1" />);
  expect(c).toHaveAttribute("aria-checked", "true");
});
