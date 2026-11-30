import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NewActivityPill } from "./NewActivityPill";

it("renders nothing when hidden and calls back when clicked", async () => {
  const f = vi.fn();
  const { rerender } = render(<NewActivityPill show={false} onClick={f} />);
  expect(screen.queryByRole("button")).toBeNull();
  rerender(<NewActivityPill show onClick={f} />);
  await userEvent.click(screen.getByRole("button", { name: /New activity/ }));
  expect(f).toHaveBeenCalled();
});
