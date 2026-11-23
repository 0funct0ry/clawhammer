import { render, screen } from "@testing-library/react";
import { CardFooter } from "./CardFooter";

it("renders children and merges className", () => {
  render(<CardFooter className="extra">hello</CardFooter>);
  const el = screen.getByText("hello");
  expect(el).toHaveClass("extra");
  expect(el).toHaveAttribute("data-slot", "CardFooter");
});
