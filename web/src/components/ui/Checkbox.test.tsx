import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Checkbox } from "./Checkbox";

it("toggles via its label", async () => {
  const fn = vi.fn();
  render(<Checkbox label="Agree" onChange={fn} />);
  await userEvent.click(screen.getByText("Agree"));
  expect(screen.getByRole("checkbox", { name: "Agree" })).toBeChecked();
  expect(fn).toHaveBeenCalled();
});
