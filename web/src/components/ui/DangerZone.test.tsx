import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { DangerZone } from "./DangerZone";

it("requires the typed name before confirming", async () => {
  const fn = vi.fn();
  render(<DangerZone actions={[{ id: "d", title: "Delete repo", button: "Delete", confirmName: "o/r", onConfirm: fn }]} />);
  await userEvent.click(screen.getByRole("button", { name: "Delete" }));
  const ok = screen.getAllByRole("button", { name: "Delete" }).at(-1)!;
  expect(ok).toBeDisabled();
  await userEvent.type(screen.getByRole("textbox"), "o/r");
  await userEvent.click(ok);
  expect(fn).toHaveBeenCalledTimes(1);
  expect(screen.queryByRole("dialog")).toBeNull();
});
