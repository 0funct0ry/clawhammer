import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Switch } from "./Switch";

it("toggles with click and keyboard", async () => {
  const fn = vi.fn();
  render(<Switch checked={false} onChange={fn} label="Notify" />);
  const s = screen.getByRole("switch", { name: "Notify" });
  expect(s).toHaveAttribute("aria-checked", "false");
  await userEvent.click(s);
  expect(fn).toHaveBeenLastCalledWith(true);
  s.focus();
  await userEvent.keyboard(" ");
  expect(fn).toHaveBeenCalledTimes(2);
});
