import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ApprovalBanner } from "./ApprovalBanner";

it("offers Approve and run to writers", async () => {
  const ok = vi.fn();
  render(<ApprovalBanner approval="required" canWrite onApprove={ok} />);
  await userEvent.click(screen.getByRole("button", { name: "Approve and run" }));
  expect(ok).not.toHaveBeenCalled();
  await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Approve and run" }));
  expect(ok).toHaveBeenCalled();
});
it("shows the notice without the button to readers, and nothing when not gated", () => {
  const { rerender, container } = render(<ApprovalBanner approval="required" canWrite={false} onApprove={() => {}} />);
  expect(screen.getByText(/waiting for approval/)).toBeInTheDocument();
  expect(screen.queryByRole("button")).toBeNull();
  rerender(<ApprovalBanner approval="none" canWrite onApprove={() => {}} />);
  expect(container).toBeEmptyDOMElement();
});
