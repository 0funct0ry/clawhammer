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

it("numbers the pages with a gap and jumps to one", async () => {
  const fn = vi.fn();
  render(<Pagination page={5} pageCount={20} onChange={fn} />);
  expect(screen.getByRole("button", { name: "Page 5" })).toHaveAttribute("aria-current", "page");
  expect(screen.getAllByText("…")).toHaveLength(2);
  await userEvent.click(screen.getByRole("button", { name: "Page 20" }));
  expect(fn).toHaveBeenCalledWith(20);
});
