import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Input } from "./Input";

it("accepts typing", async () => {
  render(<Input aria-label="name" />);
  await userEvent.type(screen.getByLabelText("name"), "abc");
  expect(screen.getByLabelText("name")).toHaveValue("abc");
  expect(screen.getByLabelText("name")).toHaveClass("input");
});
