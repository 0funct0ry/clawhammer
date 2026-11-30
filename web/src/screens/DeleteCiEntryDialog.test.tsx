import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { DeleteCiEntryDialog } from "./DeleteCiEntryDialog";

it("stays closed without a name and confirms with it", async () => {
  const onConfirm = vi.fn();
  const { rerender } = render(<DeleteCiEntryDialog name={null} noun="secret" onClose={() => {}} onConfirm={onConfirm} />);
  expect(screen.queryByRole("dialog")).toBeNull();
  rerender(<DeleteCiEntryDialog name="TOKEN" noun="secret" onClose={() => {}} onConfirm={onConfirm} />);
  await userEvent.click(screen.getByRole("button", { name: "Delete secret" }));
  expect(onConfirm).toHaveBeenCalledWith("TOKEN");
});
