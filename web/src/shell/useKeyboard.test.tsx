import { fireEvent, render } from "@testing-library/react";
import { vi } from "vitest";
import { LogView } from "../components/LogView";
import { useKeyboard, type KeyHandlers } from "./useKeyboard";

function Host({ h, path = "/" }: { h: KeyHandlers; path?: string }) {
  useKeyboard(h, path);
  return (
    <main id="main">
      <div data-row id="r1">one</div>
      <div data-row id="r2">two</div>
    </main>
  );
}
const handlers = (): KeyHandlers => ({ palette: vi.fn(), help: vi.fn(), close: vi.fn(), go: vi.fn(), fileFinder: vi.fn(), refSwitcher: vi.fn() });
const press = (key: string, init: KeyboardEventInit = {}) => fireEvent.keyDown(window, { key, ...init });

it("opens the palette with ⌘K, Ctrl K and /", () => {
  const h = handlers();
  render(<Host h={h} />);
  press("k", { metaKey: true });
  press("k", { ctrlKey: true });
  press("/");
  expect(h.palette).toHaveBeenCalledTimes(3);
});

it("opens the sheet with ? and closes with Esc", () => {
  const h = handlers();
  render(<Host h={h} />);
  press("?");
  press("Escape");
  expect(h.help).toHaveBeenCalled();
  expect(h.close).toHaveBeenCalled();
});

it("jumps with g then a letter, and ignores a stale g", () => {
  const h = handlers();
  render(<Host h={h} />);
  press("g");
  press("s");
  expect(h.go).toHaveBeenCalledWith("s");
  press("s");
  expect(h.go).toHaveBeenCalledTimes(1);
});

it("t opens the file finder and w the ref switcher", () => {
  const h = handlers();
  render(<Host h={h} />);
  press("t");
  press("w");
  expect(h.fileFinder).toHaveBeenCalled();
  expect(h.refSwitcher).toHaveBeenCalled();
});

it("j/k move the selection, o opens the row, x selects it", () => {
  const h = handlers();
  const { container } = render(<Host h={h} />);
  const r1 = container.querySelector("#r1") as HTMLElement;
  const r2 = container.querySelector("#r2") as HTMLElement;
  const click = vi.fn();
  r2.addEventListener("click", click);
  press("j");
  expect(r1).toHaveClass("sel");
  press("j");
  expect(r2).toHaveClass("sel");
  press("k");
  expect(r1).toHaveClass("sel");
  press("j");
  press("o");
  expect(click).toHaveBeenCalled();
  press("x");
  expect(r2).toHaveAttribute("data-selected", "true");
});

it("single keys do nothing while typing in a field", () => {
  const h = handlers();
  render(<><input aria-label="q" /><Host h={h} /></>);
  fireEvent.keyDown(document.querySelector("input") as HTMLElement, { key: "t" });
  expect(h.fileFinder).not.toHaveBeenCalled();
});

it("f toggles follow on a streaming run log and n / p are safe without failed Steps", () => {
  const h = handlers();
  render(<><Host h={h} /><LogView lines={[{ n: 1, step: 0, ts: "", stream: "stdout", text: "a" }]} steps={[{ idx: 0, name: "s", status: "running", conclusion: "" }]} complete={false} streaming /></>);
  const follow = document.querySelector("button[aria-pressed]") as HTMLElement;
  expect(follow).toHaveAttribute("aria-pressed", "true");
  press("f");
  expect(follow).toHaveAttribute("aria-pressed", "false");
  press("n");
  press("p");
});
