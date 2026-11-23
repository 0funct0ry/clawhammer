import { render, screen } from "@testing-library/react";
import { CardHeader } from "./CardHeader";

it("renders children and merges className", () => {
  render(<CardHeader className="extra">hello</CardHeader>);
  const el = screen.getByText("hello");
  expect(el).toHaveClass("extra");
  expect(el).toHaveAttribute("data-slot", "CardHeader");
});
