import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Dialog } from "./Dialog";

it("renders nothing when closed", () => {
  render(<Dialog open={false} title="T" onClose={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
});
it("is modal, labelled, traps focus and closes on Esc", async () => {
  const close = vi.fn();
  render(<Dialog open title="Rename" description="Pick a name" onClose={close} footer={<><button>One</button><button>Two</button></>}>body</Dialog>);
  const d = screen.getByRole("dialog", { name: "Rename" });
  expect(d).toHaveAttribute("aria-modal", "true");
  expect(d).toHaveAccessibleDescription("Pick a name");
  expect(screen.getByRole("button", { name: "One" })).toHaveFocus();
  await userEvent.tab(); await userEvent.tab();
  expect(screen.getByRole("button", { name: "One" })).toHaveFocus();
  await userEvent.keyboard("{Escape}");
  expect(close).toHaveBeenCalled();
});
it("typed-name confirm enables the action only on an exact match", async () => {
  const ok = vi.fn();
  render(<Dialog open title="Delete repo" confirmName="acme/api" confirmLabel="Delete repository" onClose={() => {}} onConfirm={ok} />);
  const btn = screen.getByRole("button", { name: "Delete repository" });
  expect(btn).toBeDisabled();
  await userEvent.type(screen.getByLabelText(/Type/), "acme/ap");
  expect(btn).toBeDisabled();
  await userEvent.type(screen.getByLabelText(/Type/), "i");
  expect(btn).toBeEnabled();
  await userEvent.click(btn);
  expect(ok).toHaveBeenCalled();
});
