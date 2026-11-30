import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ApproveRunDialog } from "./ApproveRunDialog";

it("warns about Secrets and confirms", async () => {
  const ok = vi.fn();
  render(<ApproveRunDialog open onClose={() => {}} onConfirm={ok} />);
  expect(screen.getByText(/read the Repository's Secrets/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Approve and run" }));
  expect(ok).toHaveBeenCalled();
});
it("renders nothing when closed", () => {
  render(<ApproveRunDialog open={false} onClose={() => {}} onConfirm={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
});
