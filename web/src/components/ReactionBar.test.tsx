import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ReactionBar } from "./ReactionBar";

it("toggles an existing reaction and adds a new one from the menu", async () => {
  const onToggle = vi.fn();
  render(<ReactionBar reactions={[{ emoji: "🎉", count: 2, mine: true }]} onToggle={onToggle} />);
  expect(screen.getByRole("button", { name: "🎉 2" })).toHaveAttribute("aria-pressed", "true");
  await userEvent.click(screen.getByRole("button", { name: "🎉 2" }));
  await userEvent.click(screen.getByRole("button", { name: "Add reaction" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "🚀" }));
  expect(onToggle.mock.calls).toEqual([["🎉"], ["🚀"]]);
});

it("is read-only when signed out", () => {
  render(<ReactionBar reactions={[{ emoji: "👍", count: 1, mine: false }]} onToggle={() => {}} disabled />);
  expect(screen.getByRole("button", { name: "👍 1" })).toBeDisabled();
  expect(screen.queryByRole("button", { name: "Add reaction" })).toBeNull();
});
