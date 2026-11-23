import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { Select } from "./Select";

const opts = [{ value: "a", label: "Alpha" }, { value: "b", label: "Beta" }, { value: "c", label: "Gamma", disabled: true }, { value: "d", label: "Delta" }];
function Wrap({ onChange = () => {} }: { onChange?: (v: string) => void }) {
  const [v, s] = useState("a");
  return <Select label="Greek" options={opts} value={v} onChange={(x) => { s(x); onChange(x); }} />;
}

it("is not a native select and shows the current label", () => {
  const { container } = render(<Wrap />);
  expect(container.querySelector("select")).toBeNull();
  expect(screen.getByRole("combobox", { name: "Greek" })).toHaveTextContent("Alpha");
});
it("opens a listbox with option roles and selects by click", async () => {
  const fn = vi.fn();
  render(<Wrap onChange={fn} />);
  await userEvent.click(screen.getByRole("combobox"));
  expect(screen.getAllByRole("option")).toHaveLength(4);
  expect(screen.getByRole("option", { name: /Alpha/ })).toHaveAttribute("aria-selected", "true");
  await userEvent.click(screen.getByRole("option", { name: /Beta/ }));
  expect(fn).toHaveBeenCalledWith("b");
  expect(screen.queryByRole("listbox")).toBeNull();
});
it("arrow keys skip disabled options; Enter chooses; Esc closes", async () => {
  const fn = vi.fn();
  render(<Wrap onChange={fn} />);
  screen.getByRole("combobox").focus();
  await userEvent.keyboard("{ArrowDown}");
  expect(screen.getByRole("listbox")).toBeInTheDocument();
  await userEvent.keyboard("{ArrowDown}{ArrowDown}{Enter}");
  expect(fn).toHaveBeenCalledWith("d");
  await userEvent.keyboard("{ArrowDown}{Escape}");
  expect(screen.queryByRole("listbox")).toBeNull();
});
