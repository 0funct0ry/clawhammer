import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Combobox } from "./Combobox";

const opts = [{ value: "go", label: "Go" }, { value: "rs", label: "Rust" }, { value: "gl", label: "Gleam" }];

it("filters as you type and picks with Enter", async () => {
  const fn = vi.fn();
  render(<Combobox label="Language" options={opts} value="" onChange={fn} />);
  await userEvent.type(screen.getByRole("combobox", { name: "Language" }), "g");
  expect(screen.getAllByRole("option")).toHaveLength(2);
  await userEvent.keyboard("{ArrowDown}{Enter}");
  expect(fn).toHaveBeenCalledWith("gl");
});
it("shows the empty text", async () => {
  render(<Combobox label="L" options={opts} value="" onChange={() => {}} emptyText="Nothing" />);
  await userEvent.type(screen.getByRole("combobox"), "zzz");
  expect(screen.getByText("Nothing")).toBeInTheDocument();
});
it("picks by click and Escape closes", async () => {
  const fn = vi.fn();
  render(<Combobox label="L" options={opts} value="" onChange={fn} />);
  await userEvent.click(screen.getByRole("combobox"));
  await userEvent.click(screen.getByRole("option", { name: "Rust" }));
  expect(fn).toHaveBeenCalledWith("rs");
  await userEvent.click(screen.getByRole("combobox"));
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByRole("listbox")).toBeNull();
});
