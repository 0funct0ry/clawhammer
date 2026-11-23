import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Popover } from "./Popover";

it("opens, closes on Esc and returns focus", async () => {
  render(<Popover label="Clone" trigger="Clone">hello</Popover>);
  const b = screen.getByRole("button", { name: "Clone" });
  expect(b).toHaveAttribute("aria-expanded", "false");
  await userEvent.click(b);
  expect(screen.getByRole("dialog", { name: "Clone" })).toHaveTextContent("hello");
  expect(b).toHaveAttribute("aria-expanded", "true");
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(b).toHaveFocus();
});
it("closes on outside click", async () => {
  render(<div><Popover label="P" trigger="P">x</Popover><span>out</span></div>);
  await userEvent.click(screen.getByRole("button", { name: "P" }));
  await userEvent.click(screen.getByText("out"));
  expect(screen.queryByRole("dialog")).toBeNull();
});
it("supports a render-prop child that can close", async () => {
  render(<Popover label="P" trigger="P">{(close) => <button onClick={close}>done</button>}</Popover>);
  await userEvent.click(screen.getByRole("button", { name: "P" }));
  await userEvent.click(screen.getByText("done"));
  expect(screen.queryByRole("dialog")).toBeNull();
});
