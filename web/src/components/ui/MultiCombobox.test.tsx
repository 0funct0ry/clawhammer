import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MultiCombobox } from "./MultiCombobox";

const opts = [{ value: "bug", label: "bug" }, { value: "help", label: "help wanted" }];

it("toggles options and reports the whole selection", async () => {
  const fn = vi.fn();
  render(<MultiCombobox label="Labels" options={opts} selected={["bug"]} onChange={fn} />);
  await userEvent.click(screen.getByRole("option", { name: /help wanted/ }));
  expect(fn).toHaveBeenLastCalledWith(["bug", "help"]);
  await userEvent.click(screen.getByRole("option", { name: /bug/ }));
  expect(fn).toHaveBeenLastCalledWith([]);
});

it("filters by typing and picks with Enter; single mode replaces", async () => {
  const fn = vi.fn();
  render(<MultiCombobox label="Milestone" single options={opts} selected={["bug"]} onChange={fn} />);
  await userEvent.type(screen.getByRole("searchbox"), "help{Enter}");
  expect(screen.queryByRole("option", { name: /bug/ })).toBeNull();
  expect(fn).toHaveBeenLastCalledWith(["help"]);
});

it("shows an empty message", async () => {
  render(<MultiCombobox label="Labels" options={opts} selected={[]} onChange={() => {}} />);
  await userEvent.type(screen.getByRole("searchbox"), "zzz");
  expect(screen.getByText("No matches")).toBeInTheDocument();
});
