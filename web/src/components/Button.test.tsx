import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Button } from "./Button";

it("renders mockup classes and respects disabled", async () => {
  const fn = vi.fn();
  const { rerender } = render(<Button variant="pri" sm onClick={fn}>Go</Button>);
  expect(screen.getByRole("button")).toHaveClass("btn", "pri", "sm");
  await userEvent.click(screen.getByRole("button"));
  expect(fn).toHaveBeenCalledTimes(1);
  rerender(<Button onClick={fn} disabled>Go</Button>);
  await userEvent.click(screen.getByRole("button"));
  expect(fn).toHaveBeenCalledTimes(1);
});
