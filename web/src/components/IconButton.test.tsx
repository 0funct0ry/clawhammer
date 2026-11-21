import { render, screen } from "@testing-library/react";
import { IconButton } from "./IconButton";

it("has an accessible name and optional dot", () => {
  render(<IconButton label="Notifications" dot>x</IconButton>);
  expect(screen.getByRole("button", { name: "Notifications" })).toHaveClass("ib");
  expect(screen.getByTestId("dot")).toBeInTheDocument();
});
