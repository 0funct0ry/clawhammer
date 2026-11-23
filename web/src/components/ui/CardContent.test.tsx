import { render, screen } from "@testing-library/react";
import { CardContent } from "./CardContent";

it("renders children and merges className", () => {
  render(<CardContent className="extra">hello</CardContent>);
  const el = screen.getByText("hello");
  expect(el).toHaveClass("extra");
  expect(el).toHaveAttribute("data-slot", "CardContent");
});
