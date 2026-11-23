import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Input } from "./Input";

it("types and reflects invalid state", async () => {
  render(<Input aria-label="name" aria-invalid />);
  const i = screen.getByLabelText("name");
  await userEvent.type(i, "abc");
  expect(i).toHaveValue("abc");
  expect(i).toHaveAttribute("aria-invalid", "true");
});
it("can be disabled", () => {
  render(<Input aria-label="n" disabled />);
  expect(screen.getByLabelText("n")).toBeDisabled();
});
