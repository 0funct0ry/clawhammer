import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Sheet } from "./Sheet";

it("is hidden when closed", () => {
  render(<Sheet open={false} title="Filters" onClose={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
});
it("renders content, focuses inside, closes via button and Esc", async () => {
  const close = vi.fn();
  render(<Sheet open title="Filters" onClose={close}><button>Apply</button></Sheet>);
  expect(screen.getByRole("dialog", { name: "Filters" })).toHaveAttribute("aria-modal", "true");
  expect(screen.getByRole("button", { name: "Close" })).toHaveFocus();
  await userEvent.click(screen.getByRole("button", { name: "Close" }));
  await userEvent.keyboard("{Escape}");
  expect(close).toHaveBeenCalledTimes(2);
});
