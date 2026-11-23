import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Pagination } from "./Pagination";

it("pages forward and back, disabling at the ends", async () => {
  const fn = vi.fn();
  const { rerender } = render(<Pagination page={1} pageCount={3} onChange={fn} />);
  expect(screen.getByText("Page 1 of 3")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Previous" })).toBeDisabled();
  await userEvent.click(screen.getByRole("button", { name: "Next" }));
  expect(fn).toHaveBeenCalledWith(2);
  rerender(<Pagination page={3} pageCount={3} onChange={fn} />);
  expect(screen.getByRole("button", { name: "Next" })).toBeDisabled();
});
