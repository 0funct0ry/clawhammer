import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ReviewPopover } from "./ReviewPopover";

const open = () => userEvent.click(screen.getByRole("button", { name: "Review changes" }));

it("submits the chosen verdict with the summary", async () => {
  const onSubmit = vi.fn(async () => {});
  render(<ReviewPopover owner="o" repo="r" pending={2} own={false} onSubmit={onSubmit} />);
  await open();
  expect(screen.getByText("2 pending comments will be published.")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Review summary"), "LGTM");
  await userEvent.click(screen.getByRole("button", { name: "Approve" }));
  expect(onSubmit).toHaveBeenCalledWith("approved", "LGTM");
});

it("blocks Comment and Request changes with nothing to say, and Approve on your own PR", async () => {
  render(<ReviewPopover owner="o" repo="r" pending={0} own onSubmit={async () => {}} />);
  await open();
  expect(screen.getByRole("button", { name: "Comment" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "Request changes" })).toBeDisabled();
  expect(screen.getByRole("button", { name: "Approve" })).toBeDisabled();
});

it("stays open when the submit fails", async () => {
  render(<ReviewPopover owner="o" repo="r" pending={1} own={false} onSubmit={async () => { throw new Error("no"); }} />);
  await open();
  await userEvent.click(screen.getByRole("button", { name: "Request changes" }));
  expect(screen.getByLabelText("Review summary")).toBeInTheDocument();
});
