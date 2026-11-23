import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { BatchApplyBar } from "./BatchApplyBar";

it("shows the count and applies or clears", async () => {
  const onApply = vi.fn(), onClear = vi.fn();
  render(<BatchApplyBar count={2} onApply={onApply} onClear={onClear} />);
  expect(screen.getByText("2 suggestions in batch")).toBeInTheDocument();
  await userEvent.click(screen.getByText("Commit suggestions"));
  await userEvent.click(screen.getByText("Clear"));
  expect(onApply).toHaveBeenCalled();
  expect(onClear).toHaveBeenCalled();
});

it("renders nothing for an empty batch", () => {
  const { container } = render(<BatchApplyBar count={0} onApply={vi.fn()} onClear={vi.fn()} />);
  expect(container).toBeEmptyDOMElement();
});
