import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MirrorConfirmDialog } from "./MirrorConfirmDialog";

it("explains the action and confirms with its own button", async () => {
  const onConfirm = vi.fn();
  render(<MirrorConfirmDialog action="convert" url="https://x/y.git" onClose={() => {}} onConfirm={onConfirm} />);
  expect(screen.getByText(/All data is kept/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Convert" }));
  expect(onConfirm).toHaveBeenCalledWith("convert");
});

it("renders nothing when closed", () => {
  render(<MirrorConfirmDialog action={null} url="" onClose={() => {}} onConfirm={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
});
