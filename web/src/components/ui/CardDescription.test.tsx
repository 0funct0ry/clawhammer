import { render, screen } from "@testing-library/react";
import { CardDescription } from "./CardDescription";

it("renders children and merges className", () => {
  render(<CardDescription className="extra">hello</CardDescription>);
  const el = screen.getByText("hello");
  expect(el).toHaveClass("extra");
  expect(el).toHaveAttribute("data-slot", "CardDescription");
});
