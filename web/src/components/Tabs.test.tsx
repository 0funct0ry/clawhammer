import css from "../styles/app.css?raw";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { Tabs } from "./Tabs";

it("subnav marks the active link", () => {
  render(<Router><Tabs items={[{ id: "a", label: "A", to: "/a" }, { id: "b", label: "B", to: "/b", count: 3 }]} active="a" /></Router>);
  expect(screen.getByRole("tab", { name: "A" })).toHaveClass("on");
  expect(screen.getByText("3")).toHaveClass("c");
});

it("tabs variant selects by button", async () => {
  const fn = vi.fn();
  render(<Tabs variant="tabs" items={[{ id: "a", label: "A" }, { id: "b", label: "B" }]} active="a" onSelect={fn} />);
  await userEvent.click(screen.getByRole("tab", { name: "B" }));
  expect(fn).toHaveBeenCalledWith("b");
});

it("never scrolls vertically: both variants hide overflow-y via the shared stylesheet", () => {
  const flat = css.replace(/\s+/g, "");
  for (const sel of [".subnav{", ".tabs{"]) {
    const start = flat.indexOf(sel);
    expect(start).toBeGreaterThan(-1);
    const rule = flat.slice(start, flat.indexOf("}", start));
    expect(rule).toContain("overflow-y:hidden");
    expect(rule).not.toContain("border-bottom");
  }
  expect(flat).not.toMatch(/\.(subnava|tabsbutton)\{[^}]*margin-bottom:-1px/);
});
