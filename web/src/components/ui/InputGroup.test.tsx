import { render, screen } from "@testing-library/react";
import { InputGroup } from "./InputGroup";

it("renders leading, control and trailing", () => {
  render(<InputGroup leading={<span>@</span>} trailing={<span>.com</span>}><input aria-label="u" /></InputGroup>);
  expect(screen.getByText("@")).toBeInTheDocument();
  expect(screen.getByLabelText("u")).toBeInTheDocument();
  expect(screen.getByText(".com")).toBeInTheDocument();
});
