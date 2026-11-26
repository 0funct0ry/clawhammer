import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { DropdownMenu, type MenuEntry } from "./DropdownMenu";

const mk = (fn = vi.fn()): MenuEntry[] => [
  { type: "label", label: "Account" },
  { label: "Profile", onSelect: fn, shortcut: "G P" },
  { label: "Dark", onSelect: fn, checked: true },
  { type: "separator" },
  { label: "Sign out", onSelect: fn, destructive: true },
  { label: "Disabled", onSelect: fn, disabled: true },
];

it("opens with focus on the first item and exposes roles", async () => {
  render(<DropdownMenu label="User" trigger="U" items={mk()} />);
  await userEvent.click(screen.getByRole("button", { name: "User" }));
  expect(screen.getByRole("menu", { name: "User" })).toBeInTheDocument();
  expect(screen.getByRole("menuitem", { name: /Profile/ })).toHaveFocus();
  expect(screen.getByRole("menuitemcheckbox", { name: /Dark/ })).toHaveAttribute("aria-checked", "true");
  expect(screen.getByRole("separator")).toBeInTheDocument();
});
it("moves with arrows (wrapping, skipping disabled), selects with Enter", async () => {
  const fn = vi.fn();
  render(<DropdownMenu label="User" trigger="U" items={mk(fn)} />);
  await userEvent.click(screen.getByRole("button", { name: "User" }));
  await userEvent.keyboard("{ArrowDown}{ArrowDown}");
  expect(screen.getByRole("menuitem", { name: "Sign out" })).toHaveFocus();
  await userEvent.keyboard("{ArrowDown}");
  expect(screen.getByRole("menuitem", { name: /Profile/ })).toHaveFocus();
  await userEvent.keyboard("{End}");
  expect(screen.getByRole("menuitem", { name: "Sign out" })).toHaveFocus();
  await userEvent.keyboard("{Enter}");
  expect(fn).toHaveBeenCalledTimes(1);
  expect(screen.queryByRole("menu")).toBeNull();
});
it("Escape closes and returns focus to the trigger", async () => {
  render(<DropdownMenu label="User" trigger="U" items={mk()} />);
  const b = screen.getByRole("button", { name: "User" });
  await userEvent.click(b);
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByRole("menu")).toBeNull();
  expect(b).toHaveFocus();
});
it("opens with ArrowDown on the trigger", async () => {
  render(<DropdownMenu label="User" trigger="U" items={mk()} />);
  screen.getByRole("button", { name: "User" }).focus();
  await userEvent.keyboard("{ArrowDown}");
  expect(screen.getByRole("menu")).toBeInTheDocument();
});
it("does not fire disabled items", async () => {
  const fn = vi.fn();
  render(<DropdownMenu label="User" trigger="U" items={mk(fn)} />);
  await userEvent.click(screen.getByRole("button", { name: "User" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Disabled" }));
  expect(fn).not.toHaveBeenCalled();
});

it("renders a header block and icons, and reserves the check column only for checkable menus", async () => {
  const items: MenuEntry[] = [{ type: "header", content: <b>Card</b> }, { label: "Plain", icon: <svg data-testid="ic" />, onSelect: () => {}, shortcut: "G S" }];
  const { unmount } = render(<DropdownMenu label="User" trigger="U" items={items} />);
  await userEvent.click(screen.getByRole("button", { name: "User" }));
  expect(screen.getByText("Card")).toBeInTheDocument();
  expect(screen.getByTestId("ic")).toBeInTheDocument();
  expect(screen.getByRole("menuitem").querySelector(".w-4")).toBeNull();
  unmount();
  render(<DropdownMenu label="User" trigger="U" items={mk()} />);
  await userEvent.click(screen.getByRole("button", { name: "User" }));
  expect(screen.getByRole("menuitemcheckbox").querySelector(".w-4")).not.toBeNull();
});
