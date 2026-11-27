import { render, screen } from "@testing-library/react";
import { FormRow } from "./FormRow";

it("labels the control and shows help", () => {
  render(<FormRow label="Name" help="Public" htmlFor="n"><input id="n" /></FormRow>);
  expect(screen.getByLabelText("Name")).toBeInTheDocument();
  expect(screen.getByText("Public")).toBeInTheDocument();
});
