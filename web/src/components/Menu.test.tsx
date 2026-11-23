import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Menu } from "./Menu";

it("opens, selects and closes", async () => {
  const pick = vi.fn();
  render(<Menu label="Sort" trigger="Sort" items={[{ id: "a", label: "Newest", onSelect: pick, group: "Order" }]} />);
  expect(screen.queryByRole("menu")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Sort" }));
  expect(screen.getByText("Order")).toHaveClass("grp");
  await userEvent.click(screen.getByRole("menuitem", { name: "Newest" }));
  expect(pick).toHaveBeenCalled();
  expect(screen.queryByRole("menu")).toBeNull();
});

it("shows header, icons, shortcut hints, dividers and danger style", async () => {
  render(<Menu label="Account" header={<b>Daniel</b>} trigger="x" items={[
    { id: "a", label: "Profile", icon: <i data-testid="ic" />, shortcut: "?", onSelect: () => {} },
    { id: "b", label: "Sign out", divider: true, danger: true, onSelect: () => {} },
  ]} />);
  await userEvent.click(screen.getByRole("button", { name: "Account" }));
  expect(screen.getByText("Daniel").parentElement).toHaveClass("mhead");
  expect(screen.getByTestId("ic").parentElement).toHaveClass("mi");
  expect(screen.getByText("?")).toHaveClass("kbd");
  expect(screen.getByRole("separator")).toBeInTheDocument();
  expect(screen.getByRole("menuitem", { name: "Sign out" })).toHaveClass("danger");
});

it("hides the trigger tooltip while open and supports arrow keys", async () => {
  render(<Menu label="Account" trigger="x" items={[{ id: "a", label: "One", onSelect: () => {} }, { id: "b", label: "Two", onSelect: () => {} }]} />);
  const t = screen.getByRole("button", { name: "Account" });
  expect(t).toHaveAttribute("title", "Account");
  await userEvent.click(t);
  expect(t).not.toHaveAttribute("title");
  await userEvent.keyboard("{ArrowDown}");
  expect(screen.getByRole("menuitem", { name: "One" })).toHaveFocus();
  await userEvent.keyboard("{ArrowDown}");
  expect(screen.getByRole("menuitem", { name: "Two" })).toHaveFocus();
});

it("is clamped inside the viewport every time it opens near the right edge", async () => {
  vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(240);
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue({ left: 900, right: 930, top: 0, bottom: 30, width: 30, height: 30, x: 900, y: 0, toJSON: () => ({}) });
  Object.defineProperty(document.documentElement, "clientWidth", { configurable: true, value: 1000 });
  render(<Menu label="Account" trigger="x" items={[{ id: "a", label: "One", onSelect: () => {} }]} />);
  const t = screen.getByRole("button", { name: "Account" });
  for (let i = 0; i < 3; i++) {
    await userEvent.click(t);
    const m = screen.getByRole("menu");
    expect(m.style.position).toBe("fixed");
    expect(m.style.left).toBe("752px"); // 1000 - 240 - 8
    expect(m.style.top).toBe("36px");
    await userEvent.click(t);
  }
  vi.restoreAllMocks();
});

it("opens when the trigger's icon child is clicked and reports aria-expanded", async () => {
  const user = userEvent.setup();
  render(<Menu label="Create" triggerClass="ib" trigger={<svg data-testid="icon" />} items={[{ id: "a", label: "New Repository", onSelect: () => {} }]} />);
  const btn = screen.getByRole("button", { name: "Create" });
  expect(btn).toHaveAttribute("aria-expanded", "false");
  expect(btn).toHaveClass("mtrig");
  await user.click(screen.getByTestId("icon"));
  expect(btn).toHaveAttribute("aria-expanded", "true");
  expect(btn).toHaveAttribute("aria-controls", screen.getByRole("menu").id);
});

it("menu items never submit an enclosing form", async () => {
  const onSubmit = vi.fn((e: { preventDefault: () => void }) => e.preventDefault());
  render(<form onSubmit={onSubmit}><Menu label="Pick" trigger="Pick" items={[{ id: "a", label: "Alpha", onSelect: () => {} }]} /></form>);
  await userEvent.click(screen.getByRole("button", { name: "Pick" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Alpha" }));
  expect(onSubmit).not.toHaveBeenCalled();
});
