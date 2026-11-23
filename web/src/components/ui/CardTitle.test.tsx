import { render, screen } from "@testing-library/react";
import { CardTitle } from "./CardTitle";

it("renders children and merges className", () => {
  render(<CardTitle className="extra">hello</CardTitle>);
  const el = screen.getByText("hello");
  expect(el).toHaveClass("extra");
  expect(el).toHaveAttribute("data-slot", "CardTitle");
});
