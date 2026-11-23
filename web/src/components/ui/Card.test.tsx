import { render, screen } from "@testing-library/react";
import { Card } from "./Card";

it("renders children and merges className", () => {
  render(<Card className="extra">hello</Card>);
  const el = screen.getByText("hello");
  expect(el).toHaveClass("extra");
  expect(el).toHaveAttribute("data-slot", "Card");
});
