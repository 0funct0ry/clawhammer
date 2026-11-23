import { render, screen } from "@testing-library/react";
import { Field } from "./Field";
import { Input } from "./Input";

it("wires label, help and error to the control", () => {
  render(<Field label="Name" help="Pick one" error="Required"><Input /></Field>);
  const i = screen.getByLabelText("Name");
  expect(i).toHaveAttribute("aria-invalid", "true");
  expect(i.getAttribute("aria-describedby")).toContain("-help");
  expect(screen.getByRole("alert")).toHaveTextContent("Required");
  expect(screen.getByText("Pick one")).toBeInTheDocument();
});
it("omits error wiring when valid", () => {
  render(<Field label="Name"><Input /></Field>);
  expect(screen.getByLabelText("Name")).not.toHaveAttribute("aria-invalid");
});
