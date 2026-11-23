import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { RadioGroup } from "./RadioGroup";

const opts = [{ value: "a", label: "Alpha" }, { value: "b", label: "Beta" }];

it("selects and reports", async () => {
  const fn = vi.fn();
  render(<RadioGroup label="pick" options={opts} value="a" onChange={fn} />);
  expect(screen.getByRole("radiogroup", { name: "pick" })).toBeInTheDocument();
  expect(screen.getByRole("radio", { name: "Alpha" })).toBeChecked();
  await userEvent.click(screen.getByRole("radio", { name: "Beta" }));
  expect(fn).toHaveBeenCalledWith("b");
});
