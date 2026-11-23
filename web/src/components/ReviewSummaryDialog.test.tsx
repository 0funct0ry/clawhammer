import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ReviewSummaryDialog } from "./ReviewSummaryDialog";

const show = (over: Partial<Parameters<typeof ReviewSummaryDialog>[0]> = {}) => {
  const onSubmit = vi.fn().mockResolvedValue(undefined);
  const onClose = vi.fn();
  render(<ReviewSummaryDialog open owner="o" repo="r" pending={2} own={false} onClose={onClose} onSubmit={onSubmit} {...over} />);
  return { onSubmit, onClose };
};

it("submits the chosen verdict with the summary", async () => {
  const { onSubmit } = show();
  expect(screen.getByText("2 pending comments will be published.")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Review summary"), "nice");
  await userEvent.click(screen.getByLabelText(/Approve/));
  await userEvent.click(screen.getByText("Submit review"));
  expect(onSubmit).toHaveBeenCalledWith("approved", "nice");
});

it("disables approve and request changes for the author", () => {
  show({ own: true });
  expect(screen.getByLabelText(/Approve/)).toBeDisabled();
  expect(screen.getByLabelText(/Request changes/)).toBeDisabled();
  expect(screen.getByLabelText(/Comment/)).toBeEnabled();
});

it("needs something to say when nothing is pending", () => {
  show({ pending: 0 });
  expect(screen.getByText("Submit review")).toBeDisabled();
});

it("renders nothing when closed", () => {
  show({ open: false });
  expect(screen.queryByRole("dialog")).toBeNull();
});
